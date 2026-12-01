<script setup lang="ts">
useSeoMeta({
  title: 'Terms of Use',
  description:
    'The terms that govern accounts, provider listings, bookings, quotes, subscriptions and shipment responsibilities on the BOL Nigerian logistics marketplace.',
})

const reviewNotes = [
  'Insert the registered company name, RC number and registered address for the contracting BOL entity.',
  'Confirm the governing law and the courts that will hear disputes, including whether Lagos State is the agreed venue.',
  'Confirm whether a liability cap will apply to BOL and, if so, how it is calculated.',
  'Confirm claim windows for lost or damaged parcels, and the provider terms that apply to them.',
  'Confirm the refund, cancellation and failed-collection policy with finance and operations before relying on it.',
  'Have Nigerian counsel review the subscription, consumer-protection and dispute clauses.',
]

const prohibitedItems = [
  'Cash, negotiable instruments and items of unusual value without declaration',
  'Live animals, human remains and protected wildlife products',
  'Weapons, ammunition, explosives and hazardous or flammable materials',
  'Narcotics, counterfeit goods and any item that is illegal to possess, sell or transport',
  'Pornographic material, stolen property and items that infringe intellectual property',
  'Perishables or temperature-sensitive goods unless the provider has agreed in writing to carry them',
]
</script>

<template>
  <LegalPage
    title="Terms of Use"
    intro="These terms govern the BOL marketplace. They explain what BOL does, what shippers and logistics providers are responsible for, and how bookings, prices, subscriptions and disputes are handled."
    :review-notes="reviewNotes"
  >
    <section>
      <h2>1. Agreement to these terms</h2>
      <p>
        By accessing BOL, creating an account, publishing a booking page, submitting a booking
        request or using any part of the marketplace, you agree to these Terms of Use and our
        <NuxtLink to="/privacy">Privacy Policy</NuxtLink>. If you are using BOL for a company, you
        confirm that you have authority to bind that company.
      </p>
      <p>
        You must be at least 18 years old and able to enter into a binding contract under Nigerian
        law. If you do not agree to these terms, do not use BOL.
      </p>
      <p class="legal-note">
        Confirmation needed: the registered legal entity, RC number, registered address and
        contracting details for BOL must be inserted here before these terms are final.
      </p>
    </section>

    <section>
      <h2>2. What BOL is — and what it is not</h2>
      <p>
        BOL is a marketplace and software platform. It lets logistics providers publish their
        service coverage and prices, receive booking requests, manage delivery operations and give
        customers a tracking record. It lets shippers compare published options and book directly
        with a provider.
      </p>
      <p>
        <strong>BOL is not a carrier, freight forwarder or insurer.</strong> The provider you choose
        is responsible for collecting, carrying and delivering the parcel, for the price it quotes
        and for the way it handles a claim. A booking creates a contract between the shipper and the
        provider. BOL is not a party to that contract.
      </p>
      <p>
        BOL does not guarantee that a provider will accept a request, that a parcel will arrive
        within an estimate, or that a particular route will remain available. Providers set their
        own coverage, capacity and service terms.
      </p>
    </section>

    <section>
      <h2>3. Accounts and security</h2>
      <ul>
        <li>Provide accurate, current information and keep it up to date.</li>
        <li>Keep your password and sign-in credentials confidential.</li>
        <li>Tell us immediately if you suspect unauthorised access to your account.</li>
        <li>
          You are responsible for activity carried out through your account, including actions by
          staff you invite and drivers you create, within the access you grant them.
        </li>
        <li>
          We may suspend or restrict an account to investigate fraud, abuse, security issues, a
          legal requirement or a breach of these terms.
        </li>
      </ul>
      <p>
        Provider companies may have more than one staff account. The company owner is responsible
        for assigning appropriate roles and removing access when a person leaves.
      </p>
    </section>

    <section>
      <h2>4. Logistics provider terms</h2>
      <h3>4.1 Verification and eligibility</h3>
      <p>
        A provider must submit accurate company details and its registered CAC business name. A BOL
        administrator reviews the profile before it is marked verified. Verification confirms the
        details BOL has reviewed; it is not a guarantee of the provider’s performance, licensing or
        financial standing. You must hold any licence, permit or insurance required to operate your
        business and the vehicles you use.
      </p>

      <h3>4.2 Coverage, routes and prices</h3>
      <ul>
        <li>
          Publish only routes, service zones and hand-off options you can actually operate. Routes
          are directional; publish each direction separately.
        </li>
        <li>
          Keep base prices, included weight, extra-kilogram fees, pickup and delivery estimates
          accurate and current.
        </li>
        <li>
          If a price shown to a customer is an estimate, confirm the final price before accepting
          the request. An accepted confirmed price applies to that booking.
        </li>
        <li>
          Do not advertise a service, location or capability you do not provide, and do not
          misrepresent your verification status.
        </li>
      </ul>

      <h3>4.3 Requests, acceptance and delivery</h3>
      <ul>
        <li>
          Review requests honestly and promptly. Accept only work you can complete, and decline
          work you cannot.
        </li>
        <li>Assign an appropriate driver and update the shipment status as the parcel moves.</li>
        <li>
          Handle the parcel with reasonable care from collection to delivery, and follow the
          customer’s lawful delivery instructions.
        </li>
        <li>
          Do not ask a customer to pay an amount different from the confirmed price after
          acceptance. If a genuine error affects the booking, explain it in writing and contact BOL
          support.
        </li>
        <li>
          Record delivery payments honestly. BOL’s payment record is a record of what the provider
          states it received; BOL does not verify or hold those funds.
        </li>
      </ul>

      <h3>4.4 Drivers and rider links</h3>
      <p>
        Driver profiles and rider links are private. You are responsible for who you give access to,
        for the driver’s conduct during a delivery and for deactivating a link or driver account
        when it should no longer be used. Live location sharing is controlled by the driver and may
        not be available on every device or shipment.
      </p>

      <h3>4.5 Customer data</h3>
      <p>
        A provider may use shipper and receiver data only to fulfil the booking, provide customer
        support, keep lawful business records and meet legal obligations. It must not sell that data,
        use it for unrelated marketing without a lawful basis, or disclose it except as permitted by
        law. Providers must keep customer data secure and report suspected incidents to BOL without
        undue delay.
      </p>

      <h3>4.6 Prohibited and restricted items</h3>
      <p>
        Providers must publish the categories they accept and may refuse an item that is unlawful,
        unsafe, improperly packaged or outside their published service. Providers must not accept
        prohibited items listed in section 6.
      </p>
    </section>

    <section>
      <h2>5. Shipper terms</h2>
      <ul>
        <li>
          Describe the package accurately — contents, category, weight, dimensions and value. A
          provider may reprice or refuse a parcel that differs materially from the declaration.
        </li>
        <li>Package the parcel appropriately for the journey and the item inside it.</li>
        <li>Do not send prohibited items or use BOL for an unlawful purpose.</li>
        <li>
          Make the sender and receiver available at the agreed place and time, and provide a reachable
          phone number for both.
        </li>
        <li>
          Pay the provider the confirmed delivery price through the method the provider accepts. BOL
          does not collect the delivery fee.
        </li>
        <li>
          Check the parcel and report loss, damage or a delivery problem promptly with enough detail
          for the provider to investigate.
        </li>
      </ul>
      <p>
        Declaring an item value is not insurance. It records what the shipper says the item is worth
        for the booking record; it does not create cover, a guarantee or an obligation for BOL to pay
        a claim.
      </p>
    </section>

    <section>
      <h2>6. Prohibited items and acceptable use</h2>
      <p>You may not send, offer to send or accept:</p>
      <ul>
        <li v-for="item in prohibitedItems" :key="item">{{ item }}</li>
      </ul>
      <p>
        You may not scrape the platform, attempt to bypass access controls, interfere with other
        users, upload malicious code, impersonate another person or company, post false reviews, or
        use BOL to harass, defraud or mislead anyone.
      </p>
    </section>

    <section>
      <h2>7. Bookings, quotes and price adjustments</h2>
      <ul>
        <li>
          <strong>A request is not a confirmed shipment.</strong> It becomes a delivery only when the
          provider accepts it.
        </li>
        <li>
          Results labelled as an estimate may change when the provider confirms details such as exact
          dimensions, weight or handling needs. The provider should confirm the final price before
          accepting.
        </li>
        <li>
          A quote shown in a marketplace search has an expiry time. After it expires, search again
          for current pricing.
        </li>
        <li>
          Each booking request goes to one provider. BOL does not automatically place the same parcel
          with several providers.
        </li>
        <li>
          A provider may decline a request. If a confirmed booking later needs to change, the shipper
          and provider should agree the change in writing; BOL support can help when the issue is
          with the platform.
        </li>
      </ul>
    </section>

    <section>
      <h2>8. Cancellations and failed collection</h2>
      <p>
        A shipper may cancel a booking where the shipment is still eligible for cancellation in the
        dashboard. Once a parcel has been collected, the provider controls the shipment and the
        shipper should contact the provider directly. Any cancellation, failed-collection or return
        charge is set by the provider and should be communicated before it is applied.
      </p>
      <p class="legal-note">
        Confirmation needed: adopt and publish a standard cancellation window, failed-collection fee
        position and return-to-sender process. The platform currently allows cancellation only where
        the booking state permits it; it does not define a universal commercial cancellation policy.
      </p>
    </section>

    <section>
      <h2>9. Payments, subscriptions and refunds</h2>
      <h3>9.1 Delivery payments</h3>
      <p>
        The delivery fee is set by the provider and paid to the provider. BOL does not hold shipment
        funds, act as escrow or guarantee a provider’s payment terms. Where a provider records a cash,
        POS or bank-transfer payment, that record and its receipt appear against the shipment.
      </p>

      <h3>9.2 BOL subscriptions</h3>
      <ul>
        <li>
          Some provider plans and optional tools are paid. Plan prices are shown in Nigerian naira
          and may change with notice before your next billing period.
        </li>
        <li>
          Paid plans are billed through our payment partner, Bachs. By subscribing, you authorise
          recurring charges for the plan you select until you cancel or change it.
        </li>
        <li>
          You can change or cancel a plan from Plan &amp; billing. A cancellation normally takes
          effect at the end of the current billing period; access to plan-limited features follows
          the plan that is active.
        </li>
        <li>
          Features marked “Coming soon” or “Soon” are not included in a paid plan until they are
          released. Paying for a plan does not buy a feature that is not yet available.
        </li>
      </ul>

      <h3>9.3 Refunds</h3>
      <p>
        Refund requests are reviewed case by case and are not automatic. If you believe you were
        charged in error, contact
        <a href="mailto:hello@basedonlogistics.com">hello@basedonlogistics.com</a> with your account
        and payment details. Nothing in these terms limits a refund or remedy you are entitled to
        under Nigerian law.
      </p>
      <p class="legal-note">
        Confirmation needed: agree the formal refund policy for subscription charges (including
        duplicate charges, unused periods and failed renewals) and confirm the tax treatment of plan
        fees before publishing a binding position.
      </p>
    </section>

    <section>
      <h2>10. Delivery, risk and claims</h2>
      <p>
        The provider is responsible for the parcel from collection until delivery, subject to its own
        service terms and applicable law. Risk in the parcel passes as agreed between the shipper and
        the provider; BOL does not take possession of the parcel at any point.
      </p>
      <p>
        If a parcel is delayed, damaged or missing, contact the provider first. You can also record a
        support report against the shipment so the provider and BOL support see the same history.
        BOL can help with the platform record and can intervene when a provider cannot resolve an
        issue, but BOL does not adjudicate the provider’s liability or pay carrier claims.
      </p>
      <p>
        No insurance product is offered through BOL today. Any insurance mentioned on a plan or
        roadmap is planned and is not available until it is released with a licensed partner.
      </p>
      <p class="legal-note">
        Confirmation needed: agree a claim notification window, the evidence a provider must keep,
        and how a provider’s liability is described in its own terms.
      </p>
    </section>

    <section>
      <h2>11. Reviews and user content</h2>
      <p>
        Reviews must reflect a genuine experience with the provider. Do not post content that is
        false, defamatory, discriminatory, obscene or unlawful, or that contains another person’s
        private information. By posting a review or uploading branding, you confirm you have the
        right to do so and grant BOL a non-exclusive licence to display that content on the platform.
        We may remove content that breaches these terms or the law.
      </p>
    </section>

    <section>
      <h2>12. Intellectual property</h2>
      <p>
        BOL owns the platform, its software, design and brand. Providers retain ownership of their
        own company name, logo, images and content, and grant BOL a licence to host and display them
        for the purpose of running their booking page and marketplace listing. You may not copy,
        resell or reverse-engineer the platform except as permitted by law.
      </p>
    </section>

    <section>
      <h2>13. Third-party services</h2>
      <p>
        BOL uses third-party services for hosting, storage, email, messaging, mapping, bot
        protection, sign-in and payments. These services may have their own terms and privacy
        policies. BOL is not responsible for a third party’s independent acts or omissions, but we
        choose providers with care and require appropriate safeguards where personal data is
        involved.
      </p>
    </section>

    <section>
      <h2>14. Availability and disclaimers</h2>
      <p>
        We work to keep BOL available and accurate, but the platform is provided on an “as available”
        basis. Coverage, prices, estimates and provider availability change. We do not warrant that
        the platform will be uninterrupted, error-free or that every listing is complete. Nothing in
        these terms excludes a warranty or right that cannot lawfully be excluded under Nigerian law,
        including applicable consumer protection rights.
      </p>
    </section>

    <section>
      <h2>15. Limitation of liability</h2>
      <p>
        To the maximum extent permitted by law, BOL is not liable for indirect or consequential loss,
        loss of profit, loss of business or loss arising from a provider’s carriage, pricing, delay,
        damage, loss or failure to deliver. BOL is not the carrier and does not control the provider’s
        operations.
      </p>
      <p>
        Where liability cannot be excluded, BOL’s liability arising from the marketplace is limited to
        the amount the law requires. Nothing in these terms limits liability for fraud, wilful
        misconduct, death or personal injury caused by negligence, or any liability that cannot be
        limited by law.
      </p>
      <p class="legal-note">
        Confirmation needed: decide whether a specific liability cap applies to BOL (for example a
        multiple of fees paid in the previous twelve months) and have counsel confirm it is
        enforceable in Nigeria.
      </p>
    </section>

    <section>
      <h2>16. Indemnity</h2>
      <p>
        You agree to indemnify BOL against claims, losses and reasonable costs arising from your
        breach of these terms, your unlawful use of the platform, content you upload, or a shipment
        you arrange or carry in breach of applicable law. This does not apply to the extent the claim
        results from BOL’s own breach or negligence.
      </p>
    </section>

    <section>
      <h2>17. Suspension and termination</h2>
      <p>
        You may stop using BOL at any time. We may suspend or terminate access if you breach these
        terms, if required by law, or to protect users, providers or the platform. Where reasonable,
        we will give notice and an opportunity to resolve the issue. Records needed for legal, tax,
        fraud-prevention or dispute purposes may be retained after an account is closed, as described
        in the Privacy Policy.
      </p>
    </section>

    <section>
      <h2>18. Changes to these terms</h2>
      <p>
        We may update these terms to reflect changes to the product, the law or our operations. The
        “last updated” date will change, and material changes will be communicated through the
        product or by email where appropriate. If you continue to use BOL after the updated terms
        take effect, you accept them.
      </p>
    </section>

    <section>
      <h2>19. Governing law and disputes</h2>
      <p>
        These terms are governed by the laws of the Federal Republic of Nigeria. Before starting
        formal proceedings, you agree to contact us and attempt to resolve the dispute in good faith.
        If that fails, the courts of Nigeria have jurisdiction, subject to any right you have to bring
        a claim in another permitted forum.
      </p>
      <p class="legal-note">
        Confirmation needed: confirm whether the parties will agree to the exclusive jurisdiction of
        the courts of Lagos State, and whether mediation or arbitration should be a required first
        step.
      </p>
    </section>

    <section>
      <h2>20. Contact</h2>
      <p>
        Questions about these terms can be sent to
        <a href="mailto:hello@basedonlogistics.com">hello@basedonlogistics.com</a> or by post to
        BOL (based on logistics), Lagos, Nigeria. Include your account email and, where relevant, the
        tracking code so we can find the right record.
      </p>
    </section>
  </LegalPage>
</template>
