// Command plunk-setup provisions the BOL welcome and provider-onboarding emails
// in Plunk. It creates or updates the templates from the repository's HTML
// templates, then builds the event-triggered workflows:
//
//   - bol_customer_registered / bol_provider_registered: wait 30 minutes, send
//     the welcome email.
//   - bol_provider_onboarding_started: wait 24 hours, send the first reminder;
//     wait for bol_provider_onboarding_complete (up to 48 hours), and only if
//     it never arrives send the second reminder.
//
// Run it after Plunk is configured:
//
//	cd backend && go run ./cmd/plunk-setup
//
// It is safe to run more than once: templates are updated in place and existing
// workflows are left untouched.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/bol-platform/backend/internal/mailer"
)

type client struct {
	baseURL string
	secret  string
	http    *http.Client
}

type stepSpec struct {
	key     string
	payload map[string]any
}

type edgeSpec struct {
	from   string
	to     string
	branch string
}

type templateSpec struct {
	key      string
	name     string
	link     string
	from     string
	fromName string
}

func main() {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load()

	secret := strings.TrimSpace(os.Getenv("PLUNK_SECRET_KEY"))
	if secret == "" {
		fail("PLUNK_SECRET_KEY is required")
	}
	appURL := strings.TrimRight(getenv("APP_URL", "https://bolapp.ng"), "/")
	welcomeFrom := getenv("PLUNK_WELCOME_FROM_EMAIL", mailer.WelcomeEmail)
	supportFrom := getenv("PLUNK_SUPPORT_FROM_EMAIL", mailer.SupportEmail)
	baseURL := strings.TrimRight(getenv("PLUNK_API_BASE_URL", "https://next-api.useplunk.com"), "/")

	c := &client{baseURL: baseURL, secret: secret, http: &http.Client{Timeout: 20 * time.Second}}

	templateIDs := map[string]string{}
	templates := []templateSpec{
		{key: mailer.WelcomeEmailKey(true), name: "BOL — Welcome (provider)", link: mailer.WelcomeEmailLink(appURL, true), from: welcomeFrom, fromName: mailer.WelcomeSenderName},
		{key: mailer.WelcomeEmailKey(false), name: "BOL — Welcome (customer)", link: mailer.WelcomeEmailLink(appURL, false), from: welcomeFrom, fromName: mailer.WelcomeSenderName},
		{key: "provider_onboarding_1", name: "BOL — Provider onboarding reminder 1", link: appURL + "/onboarding", from: supportFrom, fromName: mailer.SupportSenderName},
		{key: "provider_onboarding_2", name: "BOL — Provider onboarding reminder 2", link: appURL + "/onboarding", from: supportFrom, fromName: mailer.SupportSenderName},
	}
	for _, spec := range templates {
		subject, body, err := mailer.RenderEmail(spec.key, mailer.WorkflowEmailData(appURL, spec.link))
		if err != nil {
			fail(err.Error())
		}
		id, err := c.upsertTemplate(spec.name, subject, body, spec.from, spec.fromName)
		if err != nil {
			fail(err.Error())
		}
		templateIDs[spec.key] = id
		fmt.Printf("template ready: %s (%s)\n", spec.name, id)
	}

	welcomeFlows := []struct {
		name     string
		event    string
		template string
	}{
		{"BOL — Welcome (provider)", mailer.EventProviderRegistered, mailer.WelcomeEmailKey(true)},
		{"BOL — Welcome (customer)", mailer.EventCustomerRegistered, mailer.WelcomeEmailKey(false)},
	}
	for _, flow := range welcomeFlows {
		steps := []stepSpec{
			{key: "delay", payload: step("DELAY", "Wait 30 minutes", 1, map[string]any{"amount": 30, "unit": "minutes"})},
			{key: "send", payload: emailStep("Send welcome email", 2, templateIDs[flow.template])},
		}
		edges := []edgeSpec{{from: "trigger", to: "delay"}, {from: "delay", to: "send"}}
		if err := c.ensureWorkflow(flow.name, flow.event, "Waits 30 minutes after registration, then sends the BOL welcome email.", steps, edges); err != nil {
			fail(err.Error())
		}
	}

	onboardingSteps := []stepSpec{
		{key: "delay", payload: step("DELAY", "Wait 24 hours", 1, map[string]any{"amount": 24, "unit": "hours"})},
		{key: "check", payload: step("CONDITION", "Onboarding already completed?", 2, map[string]any{
			"field":    "data.onboardingStatus",
			"operator": "equals",
			"value":    "complete",
		})},
		{key: "reminder1", payload: emailStep("Send first reminder", 3, templateIDs["provider_onboarding_1"])},
		{key: "wait", payload: step("WAIT_FOR_EVENT", "Wait for onboarding completion", 4, map[string]any{
			"eventName": mailer.EventProviderOnboardingComplete,
			"timeout":   48 * 60 * 60,
		})},
		{key: "reminder2", payload: emailStep("Send second reminder", 5, templateIDs["provider_onboarding_2"])},
		{key: "exit", payload: step("EXIT", "Onboarding completed", 3, map[string]any{"reason": "provider_onboarding_completed"})},
	}
	onboardingEdges := []edgeSpec{
		{from: "trigger", to: "delay"},
		{from: "delay", to: "check"},
		{from: "check", to: "reminder1", branch: "no"},
		{from: "check", to: "exit", branch: "yes"},
		{from: "reminder1", to: "wait"},
		// Only a timeout continues the sequence; receiving the completion event
		// leaves this transition unmatched and completes the execution.
		{from: "wait", to: "reminder2", branch: "timeout"},
	}
	if err := c.ensureWorkflow(
		"BOL — Provider onboarding reminders",
		mailer.EventProviderOnboardingStarted,
		"Sends a reminder 24 hours after a provider registers, then a second one 48 hours later unless onboarding is submitted.",
		onboardingSteps,
		onboardingEdges,
	); err != nil {
		fail(err.Error())
	}
}

// upsertTemplate creates or updates a transactional template and returns its id.
func (c *client) upsertTemplate(name, subject, body, from, fromName string) (string, error) {
	payload := map[string]any{
		"name":        name,
		"description": "BOL transactional email, sent by the matching Plunk workflow.",
		"subject":     subject,
		"body":        body,
		"from":        from,
		"fromName":    fromName,
		"replyTo":     from,
		"type":        "TRANSACTIONAL",
	}

	existing, err := c.findByName("/templates", name)
	if err != nil {
		return "", err
	}
	if existing != "" {
		if _, err := c.do(http.MethodPatch, "/templates/"+existing, payload); err != nil {
			return "", fmt.Errorf("update template %s: %w", name, err)
		}
		return existing, nil
	}

	created, err := c.do(http.MethodPost, "/templates", payload)
	if err != nil {
		return "", fmt.Errorf("create template %s: %w", name, err)
	}
	id := idOf(created)
	if id == "" {
		return "", fmt.Errorf("create template %s: response did not contain an id", name)
	}
	return id, nil
}

// ensureWorkflow creates and wires a workflow when it does not exist yet.
func (c *client) ensureWorkflow(name, event, description string, steps []stepSpec, edges []edgeSpec) error {
	existing, err := c.findByName("/workflows", name)
	if err != nil {
		return err
	}
	if existing != "" {
		fmt.Printf("workflow already exists: %s (%s) — leaving it untouched\n", name, existing)
		return nil
	}

	created, err := c.do(http.MethodPost, "/workflows", map[string]any{
		"name":         name,
		"description":  description,
		"eventName":    event,
		"enabled":      false,
		"allowReentry": false,
	})
	if err != nil {
		return fmt.Errorf("create workflow %s: %w", name, err)
	}
	workflowID := idOf(created)
	if workflowID == "" {
		return fmt.Errorf("create workflow %s: response did not contain an id", name)
	}

	// A half-built workflow would be skipped on the next run, so remove it if
	// any step or transition fails.
	fail := func(err error) error {
		if _, deleteErr := c.do(http.MethodDelete, "/workflows/"+workflowID, nil); deleteErr != nil {
			fmt.Printf("warning: could not remove incomplete workflow %s: %v\n", workflowID, deleteErr)
		}
		return fmt.Errorf("build workflow %s: %w", name, err)
	}

	workflow, err := c.do(http.MethodGet, "/workflows/"+workflowID, nil)
	if err != nil {
		return fail(err)
	}
	stepIDs := map[string]string{}
	if triggerID := findStepID(workflow, "TRIGGER"); triggerID != "" {
		stepIDs["trigger"] = triggerID
	} else {
		return fail(fmt.Errorf("trigger step not found"))
	}

	for _, spec := range steps {
		added, err := c.do(http.MethodPost, "/workflows/"+workflowID+"/steps", spec.payload)
		if err != nil {
			return fail(fmt.Errorf("add step %s: %w", spec.key, err))
		}
		id := idOf(added)
		if id == "" {
			return fail(fmt.Errorf("add step %s: response did not contain an id", spec.key))
		}
		stepIDs[spec.key] = id
	}

	for _, edge := range edges {
		body := map[string]any{
			"fromStepId": stepIDs[edge.from],
			"toStepId":   stepIDs[edge.to],
		}
		if edge.branch != "" {
			body["condition"] = map[string]string{"branch": edge.branch}
		}
		if _, err := c.do(http.MethodPost, "/workflows/"+workflowID+"/transitions", body); err != nil {
			return fail(fmt.Errorf("connect %s → %s: %w", edge.from, edge.to, err))
		}
	}

	if _, err := c.do(http.MethodPatch, "/workflows/"+workflowID, map[string]any{"enabled": true}); err != nil {
		return fail(fmt.Errorf("enable workflow: %w", err))
	}
	fmt.Printf("workflow ready: %s (%s) — triggered by %s\n", name, workflowID, event)
	return nil
}

// findByName returns the id of the first list item with a matching name.
func (c *client) findByName(path, name string) (string, error) {
	resp, err := c.do(http.MethodGet, path+"?pageSize=100&search="+url.QueryEscape(name), nil)
	if err != nil {
		return "", fmt.Errorf("list %s: %w", path, err)
	}
	for _, item := range listItems(resp) {
		if strings.EqualFold(stringField(item, "name"), name) {
			return idOf(item), nil
		}
	}
	return "", nil
}

func (c *client) do(method, path string, body any) (any, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.secret)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return decoded, nil
}

func step(kind, name string, position int, config map[string]any) map[string]any {
	return map[string]any{
		"type":        kind,
		"name":        name,
		"position":    map[string]int{"x": 260, "y": 120 + position*120},
		"config":      config,
		"autoConnect": false,
	}
}

// emailStep builds a SEND_EMAIL step. Plunk stores the template relation on the
// step itself, so the id is sent at the top level as well as in the config.
func emailStep(name string, position int, templateID string) map[string]any {
	payload := step("SEND_EMAIL", name, position, map[string]any{"templateId": templateID})
	payload["templateId"] = templateID
	return payload
}

// findStepID returns the id of the first step of the given type in a workflow
// response.
func findStepID(workflow any, stepType string) string {
	object, ok := workflow.(map[string]any)
	if !ok {
		return ""
	}
	for _, item := range listItems(object["steps"]) {
		if strings.EqualFold(stringField(item, "type"), stepType) {
			return idOf(item)
		}
	}
	return ""
}

// idOf digs an id out of common response envelopes.
func idOf(value any) string {
	switch typed := value.(type) {
	case map[string]any:
		for _, key := range []string{"id", "templateId", "workflowId"} {
			if id := stringField(typed, key); id != "" {
				return id
			}
		}
		for _, key := range []string{"data", "template", "workflow"} {
			if nested, ok := typed[key]; ok {
				if id := idOf(nested); id != "" {
					return id
				}
			}
		}
	}
	return ""
}

// listItems finds the first array in a list response.
func listItems(value any) []map[string]any {
	switch typed := value.(type) {
	case []any:
		return objects(typed)
	case map[string]any:
		for _, key := range []string{"data", "templates", "workflows", "items"} {
			if raw, ok := typed[key]; ok {
				if items := listItems(raw); len(items) > 0 {
					return items
				}
			}
		}
	}
	return nil
}

func objects(raw []any) []map[string]any {
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if object, ok := item.(map[string]any); ok {
			out = append(out, object)
		}
	}
	return out
}

func stringField(object map[string]any, key string) string {
	if value, ok := object[key].(string); ok {
		return value
	}
	return ""
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, "plunk-setup:", message)
	os.Exit(1)
}
