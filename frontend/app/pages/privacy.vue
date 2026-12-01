<script setup lang="ts">
useSeoMeta({
  title: 'Privacy Policy',
  description:
    'How BOL collects, uses, shares, stores and protects personal data across its Nigerian logistics marketplace, in line with the Nigeria Data Protection Act 2023.',
})

const reviewNotes = [
  'Insert the registered company name, RC number and registered business address for the BOL entity.',
  'Confirm the hosting and storage region used for the database, file uploads and backups.',
  'Confirm the retention periods proposed in section 6 with the operations and finance teams.',
  'Confirm whether BOL must appoint a Data Protection Officer and publish their contact details.',
  'Have Nigerian counsel review the NDPA 2023 rights wording, cross-border transfer basis and age policy.',
]
</script>

<template>
  <LegalPage
    title="Privacy Policy"
    intro="This policy explains what personal data BOL collects when you use the marketplace, why we collect it, who we share it with and the choices you have. It applies to shippers, receivers, logistics providers and their staff."
    :review-notes="reviewNotes"
  >
    <section>
      <h2>1. Who we are and what this policy covers</h2>
      <p>
        BOL (based on logistics) is a Nigerian logistics marketplace operated from Lagos, Nigeria.
        BOL provides the marketplace, public booking pages, tracking and the workspace that
        logistics companies use to manage bookings. A logistics provider — not BOL — carries the
        parcel you book.
      </p>
      <p>
        This policy covers the BOL website, provider booking pages, tracking pages, dashboards and
        related support channels. It does not cover a provider’s own records or a third-party site
        you reach from BOL. Where a provider handles your parcel, that provider is also responsible
        for the personal data it needs to complete the delivery.
      </p>
      <p class="legal-note">
        BOL processes personal data in line with the Nigeria Data Protection Act 2023 (NDPA), its
        subsidiary regulations and guidance from the Nigeria Data Protection Commission (NDPC).
      </p>
    </section>

    <section>
      <h2>2. Personal data we collect</h2>

      <h3>Account and identity data</h3>
      <ul>
        <li>Name, email address, phone number and password (stored as a one-way hash).</li>
        <li>Account type — shipper/customer or logistics company — and account status.</li>
        <li>
          If you sign in with Google, the identifier, name and email address Google returns to us.
          We do not receive your Google password.
        </li>
        <li>Email verification status, sign-in history and security events.</li>
      </ul>

      <h3>Provider and company data</h3>
      <ul>
        <li>
          Company name, registered CAC business name, description, contact details, operating hours
          and location.
        </li>
        <li>Branding assets such as a logo, favicon, cover image and brand colours.</li>
        <li>Branch details, staff invitations, roles, permissions and branch assignments.</li>
        <li>Service zones, published zone routes, prices, included weight and delivery estimates.</li>
        <li>Driver profiles, vehicle plates, phone numbers and private rider links.</li>
      </ul>

      <h3>Booking and shipment data</h3>
      <ul>
        <li>Sender and receiver names, phone numbers, addresses and map pins.</li>
        <li>Package description, category, weight, optional dimensions, item value and photos.</li>
        <li>Pickup or drop-off choice, requested dates, delivery notes and tracking codes.</li>
        <li>Shipment status changes, timeline notes and support reports.</li>
        <li>Reviews, ratings and comments left on a provider’s public booking page.</li>
      </ul>

      <h3>Payment and billing data</h3>
      <ul>
        <li>
          Subscription plan, billing status, invoices and renewal dates. Card details are handled by
          our payment partner and are not stored by BOL.
        </li>
        <li>
          Delivery payment records that a provider chooses to record — for example cash, POS or bank
          transfer — including the amount and payment status.
        </li>
        <li>
          BOL does not hold the delivery fee paid to a provider. Delivery funds move between the
          shipper and the provider.
        </li>
      </ul>

      <h3>Technical and usage data</h3>
      <ul>
        <li>IP address, browser and device information, pages viewed and actions taken.</li>
        <li>Cookies, local storage and similar technologies used for sign-in, theme and security.</li>
        <li>
          Bot-protection signals from Cloudflare Turnstile when you submit certain public forms,
          such as a review or registration.
        </li>
      </ul>
    </section>

    <section>
      <h2>3. Why we use personal data</h2>
      <p>We use personal data to:</p>
      <ul>
        <li>Create and secure accounts, verify email addresses and manage sign-in sessions.</li>
        <li>Publish a provider’s booking page and make its routes searchable to shippers.</li>
        <li>Pass a booking request to the chosen provider and show its outcome to the customer.</li>
        <li>Generate tracking codes, timelines and delivery notifications.</li>
        <li>Let providers manage requests, drivers, branches, staff and payment records.</li>
        <li>Process subscription billing, invoices and plan changes through our payment partner.</li>
        <li>Investigate support reports, fraud, abuse and security incidents.</li>
        <li>Improve the product, measure reliability and understand which features are used.</li>
        <li>Send service messages, and — where permitted — product updates you can opt out of.</li>
        <li>Meet legal, tax, accounting and regulatory obligations.</li>
      </ul>

      <h3>Lawful bases under the NDPA</h3>
      <ul>
        <li>
          <strong>Contract:</strong> data needed to create your account, publish a booking page,
          pass a booking to a provider or deliver the service you requested.
        </li>
        <li>
          <strong>Consent:</strong> optional marketing, non-essential cookies and any feature that
          asks for your permission first. You can withdraw consent at any time.
        </li>
        <li>
          <strong>Legal obligation:</strong> records we must keep for tax, accounting, fraud
          prevention or lawful requests from authorities.
        </li>
        <li>
          <strong>Legitimate interests:</strong> securing the platform, preventing abuse, improving
          reliability and supporting customers, where those interests are not overridden by your
          rights.
        </li>
      </ul>
    </section>

    <section>
      <h2>4. Who we share personal data with</h2>
      <ul>
        <li>
          <strong>The logistics provider you book.</strong> We share the sender and receiver
          details, addresses, package details and delivery notes needed to collect and deliver the
          parcel. A provider may see a customer’s booking history with that provider.
        </li>
        <li>
          <strong>Other users where you choose to share.</strong> Tracking links and booking page
          links can be forwarded. Anyone with a valid tracking link can view the status and timeline
          shown on that page.
        </li>
        <li>
          <strong>Service providers.</strong> Companies that host and operate parts of BOL, including
          cloud hosting and file storage (Cloudflare R2), transactional email (Plunk), WhatsApp
          messaging, mapping and geocoding (Geoapify), bot protection (Cloudflare Turnstile),
          subscription payments (Bachs) and Google sign-in. They receive only what they need to
          perform their service.
        </li>
        <li>
          <strong>BOL administrators.</strong> Authorised staff can review provider profiles,
          verification submissions and support reports.
        </li>
        <li>
          <strong>Professional advisers and authorities.</strong> Where required by law, court order,
          regulatory request, or to establish or defend a legal claim.
        </li>
        <li>
          <strong>A successor business.</strong> If BOL is reorganised, merged or sold, personal data
          may transfer as part of that transaction, subject to this policy and applicable law.
        </li>
      </ul>
      <p>We do not sell personal data.</p>
    </section>

    <section>
      <h2>5. Transfers outside Nigeria</h2>
      <p>
        Some service providers process data on infrastructure outside Nigeria. Where that happens,
        we rely on a permitted transfer mechanism under the NDPA and require appropriate
        confidentiality, security and data-protection terms. You can ask us for more information
        about the safeguards that apply to a specific transfer.
      </p>
      <p class="legal-note">
        Confirmation needed: list the specific countries and storage regions used by the database,
        object storage and email providers, and attach the transfer mechanism relied on for each.
      </p>
    </section>

    <section>
      <h2>6. How long we keep data</h2>
      <p>
        We keep personal data only as long as needed for the purpose it was collected, then delete
        or anonymise it. As a working guide:
      </p>
      <ul>
        <li>
          <strong>Account data:</strong> while the account is active, then for a short period to
          allow recovery and to resolve disputes.
        </li>
        <li>
          <strong>Booking, tracking and payment records:</strong> for the period needed to support
          the shipment, handle claims and meet accounting and tax obligations.
        </li>
        <li>
          <strong>Provider verification records:</strong> while the company is on BOL and for a
          reasonable period afterwards for audit and compliance.
        </li>
        <li>
          <strong>Security and audit logs:</strong> for a limited period, unless needed to
          investigate an incident.
        </li>
        <li>
          <strong>Marketing preferences:</strong> until you withdraw consent or opt out, plus a
          suppression record.
        </li>
      </ul>
      <p class="legal-note">
        Confirmation needed: replace this working guide with the approved retention schedule,
        including exact periods for bookings, invoices, audit logs and backups.
      </p>
    </section>

    <section>
      <h2>7. How we protect data</h2>
      <p>
        We use access controls, tenant isolation, hashed passwords, HttpOnly session cookies,
        encrypted connections and least-privilege staff access. Providers only see the records their
        company membership and role permissions allow. No system is perfectly secure, so you should
        use a strong, unique password and tell us promptly if you suspect unauthorised access.
      </p>
      <p>
        If a personal data breach creates a risk to your rights, we will notify the NDPC and affected
        individuals where the law requires it.
      </p>
    </section>

    <section>
      <h2>8. Your rights</h2>
      <p>Subject to the NDPA and any applicable exemptions, you have the right to:</p>
      <ul>
        <li>Be informed about how your personal data is used.</li>
        <li>Access the personal data we hold about you.</li>
        <li>Ask us to correct inaccurate or incomplete data.</li>
        <li>Ask us to delete data where there is no lawful reason to keep it.</li>
        <li>Ask us to restrict or object to certain processing.</li>
        <li>Receive certain data in a portable format.</li>
        <li>Withdraw consent where processing is based on consent.</li>
        <li>Complain to the Nigeria Data Protection Commission.</li>
      </ul>
      <p>
        To exercise a right, email
        <a href="mailto:hello@basedonlogistics.com">hello@basedonlogistics.com</a> with enough
        detail for us to identify your account. We may ask you to verify your identity. We aim to
        respond within the period required by the NDPA. If we cannot fulfil a request, we will explain
        why.
      </p>
      <p class="legal-note">
        Confirmation needed: insert the appointed Data Protection Officer’s name and contact
        details, and the internal response timeline, before publication.
      </p>
    </section>

    <section>
      <h2>9. Cookies and local storage</h2>
      <p>
        BOL uses cookies and local storage to keep you signed in, protect forms, remember your theme
        and understand basic product usage. Essential cookies are required for the service to work.
        Optional analytics or marketing cookies are used only where permitted, and you can control
        cookies through your browser settings. Blocking essential cookies may prevent sign-in or
        booking.
      </p>
    </section>

    <section>
      <h2>10. Marketing messages</h2>
      <p>
        We may send service messages about your account, a booking or a shipment. These are not
        marketing and cannot always be switched off. Where we send product news or offers, we do so
        with consent or another lawful basis, and every message includes a way to opt out. Opting out
        of marketing does not stop transactional messages.
      </p>
    </section>

    <section>
      <h2>11. Children</h2>
      <p>
        BOL is for people who can enter into a binding contract under Nigerian law. It is not
        intended for children, and we do not knowingly collect personal data from a child. If you
        believe a child has created an account, contact us so we can investigate and remove it.
      </p>
    </section>

    <section>
      <h2>12. Changes to this policy</h2>
      <p>
        We may update this policy when the product, our service providers or the law changes. The
        “last updated” date at the top will change, and material updates will be communicated
        through the product or by email where appropriate. Continuing to use BOL after an update
        means you accept the revised policy.
      </p>
    </section>

    <section>
      <h2>13. Contact and complaints</h2>
      <p>
        Questions, requests or complaints about privacy can be sent to
        <a href="mailto:hello@basedonlogistics.com">hello@basedonlogistics.com</a>. We will try to
        resolve the issue directly. You also have the right to complain to the
        <strong>Nigeria Data Protection Commission</strong>.
      </p>
    </section>
  </LegalPage>
</template>
