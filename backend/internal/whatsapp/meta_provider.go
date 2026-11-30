package whatsapp

import (
	"context"
	"time"
)

// MetaProvider implements Provider on top of the WhatsApp Cloud API.
type MetaProvider struct {
	Client    *MetaClient
	Templates *Templates
}

func NewMetaProvider(client *MetaClient, templates *Templates) *MetaProvider {
	return &MetaProvider{Client: client, Templates: templates}
}

func (p *MetaProvider) Name() string { return ProviderMeta }

func (p *MetaProvider) Send(ctx context.Context, message Message) (Receipt, error) {
	if p.Client == nil {
		return Receipt{}, ErrNotConfigured
	}
	def, err := p.Templates.Resolve(message.Template)
	if err != nil {
		return Receipt{}, err
	}
	if def.MetaName == "" {
		return Receipt{}, ErrTemplateNotConfigured
	}
	recipient, err := NormalizeRecipient(message.To)
	if err != nil {
		return Receipt{}, err
	}

	messageID, err := p.Client.SendTemplate(
		ctx, recipient, def.MetaName, def.Language, p.Templates.Params(def, message.Values),
	)
	if err != nil {
		return Receipt{}, err
	}
	return Receipt{
		Provider:  p.Name(),
		MessageID: messageID,
		To:        recipient,
		Template:  message.Template,
		Status:    StatusSent,
		SentAt:    time.Now(),
	}, nil
}
