export interface FaqItem {
  question: string
  answer: string
}

export interface FaqCategory {
  id: string
  title: string
  description: string
  items: FaqItem[]
}

export const FAQ_CATEGORIES: FaqCategory[] = [
  {
    id: 'how-it-works',
    title: 'How BOL works',
    description: 'What the platform does, and what it does not do.',
    items: [
      {
        question: 'What is BOL?',
        answer:
          'BOL (based on logistics) is a Nigerian logistics marketplace. It connects people and businesses sending parcels with logistics providers that publish prices for the routes they operate. You can compare those published options, book directly with a provider, and track the shipment from one place.',
      },
      {
        question: 'Is BOL the company carrying my parcel?',
        answer:
          'No. The logistics provider you choose is responsible for collecting, carrying and delivering the parcel. BOL provides the marketplace, the booking page, the tracking record and the tools providers use to run their side of the delivery.',
      },
      {
        question: 'Do I need an account to use BOL?',
        answer:
          'You can search routes, compare prices and book from a provider’s booking page without creating an account. You receive a tracking code and link after the request is sent. Creating a free account lets you keep every provider booking in one dashboard, save addresses and providers, and manage receipts.',
      },
      {
        question: 'Which parts of Nigeria are covered?',
        answer:
          'Coverage depends on the providers on BOL. Each provider chooses the states, LGAs and areas it serves and publishes directional routes between its service zones. If no provider has published a route for your lane yet, the search will tell you so instead of showing sample prices.',
      },
      {
        question: 'Are the prices on the search page live?',
        answer:
          'Yes. Prices come from the active zone routes published by providers at the time you search. Each result shows whether the amount is a confirmed price for that route or an estimate that the provider will confirm, including any extra-weight charge that applies to your package.',
      },
      {
        question: 'What can I send through BOL?',
        answer:
          'Providers set their own accepted item categories, which can include documents, clothing, electronics, food and other parcels. Each provider can also mark categories it will not carry or items it considers prohibited. Check the provider’s booking page before you book, and never send cash, live animals, hazardous materials or anything illegal.',
      },
    ],
  },
  {
    id: 'booking',
    title: 'Comparing and booking providers',
    description: 'From a route search to a confirmed booking request.',
    items: [
      {
        question: 'How does the comparison work?',
        answer:
          'Enter your pickup or drop-off zone, destination, package weight, optional dimensions and item category. BOL checks providers with an active route in that direction and returns their price, estimated pickup and delivery times, service type and whether pickup or hub drop-off is available.',
      },
      {
        question: 'What is the difference between pickup and drop-off?',
        answer:
          'With pickup, a provider collects from the address you pin. With drop-off, you take the parcel to a provider’s hub or branch in the origin zone, which can be cheaper on some routes. Both options appear only when the provider has enabled them for that route.',
      },
      {
        question: 'How is the delivery price calculated?',
        answer:
          'Most routes use a base price that includes a set weight, plus a published fee for each additional kilogram. Some providers work from a per-kilometre rate. Where the final amount depends on details the provider still needs to check, the result is labelled as an estimate rather than a confirmed price.',
      },
      {
        question: 'What happens after I submit a booking request?',
        answer:
          'The request goes straight to the provider. They review it and either accept it, sometimes with a final confirmed price, or decline it. If you booked through an account, the outcome appears in your dashboard. Anonymous bookings are confirmed through the contact details you left and the tracking link.',
      },
      {
        question: 'Can I book more than one provider at once?',
        answer:
          'Each booking request is sent to one provider. You can compare several options and open a provider’s booking page in a new tab, but BOL does not place the same parcel with multiple providers automatically.',
      },
      {
        question: 'How do I share a quote with someone else?',
        answer:
          'When you are signed in, each quote can be shared to WhatsApp with the route, price, delivery estimate and a booking link. For anonymous searches, copy the provider’s booking page link and send it however you prefer.',
      },
    ],
  },
  {
    id: 'tracking',
    title: 'Shipments, tracking and delivery',
    description: 'What you can see, and who to contact when something changes.',
    items: [
      {
        question: 'How do I track a shipment?',
        answer:
          'Every booking gets a tracking code and a tracking link. Open the link, or enter the code on the tracking page, to see the current status and the journey timeline. Tracking does not require an account.',
      },
      {
        question: 'Who updates the tracking status?',
        answer:
          'The provider updates the shipment as it moves through assigned, picked up, in transit, delivered or cancelled. The timeline shows the status changes and any note the provider adds.',
      },
      {
        question: 'Can I see the rider’s live location?',
        answer:
          'Providers can create private rider links. When a driver shares their location from that portal during a delivery, the provider’s workspace can show the live position. Location sharing is controlled by the driver and may not be active for every shipment.',
      },
      {
        question: 'What if my parcel is late or does not arrive?',
        answer:
          'Open the shipment and report it from the customer dashboard, or contact the provider using the number on the shipment. The provider investigates and resolves delivery issues. BOL records the report against the shipment so the history is not lost.',
      },
      {
        question: 'Who is responsible for a damaged or missing item?',
        answer:
          'The provider that carried the parcel is responsible for investigating loss or damage under its own service terms. BOL helps by keeping the booking, tracking history, declared value and your report together, but BOL is not the carrier.',
      },
      {
        question: 'Can the receiver act on the tracking page?',
        answer:
          'Not yet. Receiver-side actions such as OTP or PIN confirmation, delivery instructions and rescheduling from the tracking page are on the roadmap and marked Coming soon. Today the receiver can follow the timeline and contact the provider.',
      },
    ],
  },
  {
    id: 'providers',
    title: 'Provider registration and onboarding',
    description: 'Putting a logistics business on the marketplace.',
    items: [
      {
        question: 'How does a logistics company join BOL?',
        answer:
          'Create a provider account with the business email and company details. You then complete onboarding: company profile, contact and location, branding, and the registered CAC business name. After you submit the profile, a BOL administrator reviews it before the company is verified.',
      },
      {
        question: 'What do I need before I can receive bookings?',
        answer:
          'Your company profile needs to be complete and verified, and you need at least one service zone and one active zone route with a price. Publishing your booking page makes it available to share and to customers searching a matching route.',
      },
      {
        question: 'How do zone routes work?',
        answer:
          'A zone route is a priced direction between two service zones, for example Aba North to Aba South. You set the base price, included weight, extra-kilogram fee, pickup and delivery availability, estimated pickup and delivery times, and optionally the drop-off branch. Routes are directional, so publish each direction you operate.',
      },
      {
        question: 'Can I have more than one branch or team member?',
        answer:
          'Yes. You can create branches, invite staff and assign roles and permissions. Each staff member gets the access their role allows. Current plan limits apply to branches, routes, drivers and staff seats.',
      },
      {
        question: 'How do drivers receive assignments?',
        answer:
          'Create a driver profile in the workspace and share their private rider link. The driver sees assigned deliveries, can update progress and can share live location while on a delivery. The link stays private and can be deactivated.',
      },
      {
        question: 'Does BOL verify my business documents automatically?',
        answer:
          'Not yet. Verification currently compares the company details and the registered CAC business name you submit, and a BOL administrator reviews them manually. Automated CAC lookups and document uploads are not part of the current flow.',
      },
      {
        question: 'Can I choose the final price when I accept a request?',
        answer:
          'Yes, if your plan includes confirmed pricing. When you accept a booking request, you can review the estimate and enter the final delivery price before confirming. That amount becomes the confirmed price shown to the customer.',
      },
    ],
  },
  {
    id: 'pricing',
    title: 'Pricing and subscriptions',
    description: 'What BOL charges for, and what it does not.',
    items: [
      {
        question: 'How much does BOL cost?',
        answer:
          'Shippers can search, compare, book and track for free. Providers can start on a free plan with a verified profile, a public booking page, basic rate management, one branch, up to ten zone routes and up to two drivers. Paid plans add capacity and tools, and some premium features are still being rolled out.',
      },
      {
        question: 'Is the delivery fee paid to BOL?',
        answer:
          'No. The delivery price is set by the provider and paid to the provider. BOL does not hold shipment funds. Where a provider records a cash, POS or bank-transfer payment, that record and its receipt appear against the shipment.',
      },
      {
        question: 'How are paid subscriptions billed?',
        answer:
          'Paid plans are billed in Nigerian naira through our payment partner, Bachs. You can review your plan, payment method and renewal details under Plan & billing in your dashboard. Paid tools that are still in development are labelled Coming soon rather than presented as available.',
      },
      {
        question: 'Can I cancel or change my plan?',
        answer:
          'Yes. You can change plans or cancel from Plan & billing. A cancellation normally takes effect at the end of the current billing period, and a downgrade may be scheduled for the next renewal. Access to plan-limited features follows the plan that is active at the time.',
      },
      {
        question: 'Do you offer refunds?',
        answer:
          'Refunds are reviewed case by case and are not automatic. If you believe you were charged in error, contact hello@basedonlogistics.com with your account and payment details. Nothing in this answer limits a refund or remedy you are entitled to under Nigerian law.',
      },
      {
        question: 'Will prices change?',
        answer:
          'Plan prices and provider route prices can change. Provider price changes apply to new searches and bookings, not to a booking a provider has already accepted at a confirmed amount. Subscription price changes are communicated before they apply to your next billing period.',
      },
    ],
  },
  {
    id: 'quotes',
    title: 'Quotes and price adjustments',
    description: 'Estimates, confirmed prices and what happens when they differ.',
    items: [
      {
        question: 'Why do some results say estimate instead of confirmed?',
        answer:
          'A route can be priced from a rate that depends on details confirmed later, such as exact dimensions or handling needs. BOL labels that result as an estimate. The provider confirms the final delivery price when accepting the request.',
      },
      {
        question: 'Can a provider change the price after I book?',
        answer:
          'A provider should only confirm a different final price before accepting the request, and the customer sees that confirmed amount. If a provider asks for a change after acceptance, ask them to explain it in writing and contact BOL support if you believe it is inconsistent with the booking.',
      },
      {
        question: 'How long does a quote stay valid?',
        answer:
          'Marketplace quotes carry an expiry time shown with the result. After that, search again so the price reflects the provider’s current published route. A booking request is not a confirmed shipment until the provider accepts it.',
      },
      {
        question: 'What about extra weight or larger dimensions?',
        answer:
          'Each route states the weight included in the base price and the fee for each extra kilogram. If the parcel is heavier or larger than declared, the provider may need to reprice or decline it. Declare the package accurately to avoid surprises.',
      },
    ],
  },
  {
    id: 'accounts',
    title: 'Accounts and payments',
    description: 'Registration, receipts, addresses and account security.',
    items: [
      {
        question: 'What do I get with a free shipper account?',
        answer:
          'A free account keeps bookings from every provider in one dashboard, with saved addresses, favourite providers, saved quotes, receipts, notifications, support reports and shipment tracking. You can start with a booking and create the account afterwards if you prefer.',
      },
      {
        question: 'Can I book first and create an account later?',
        answer:
          'Yes. When a booking request is submitted without an account, BOL shows a tracking code and link. You can create an account from that confirmation screen to save the booking, or do it later and claim the booking from its reference.',
      },
      {
        question: 'Where are my receipts?',
        answer:
          'Signed-in customers can open Payments & receipts in the dashboard to see delivery charges, payment status and receipts. The receipt belongs to the booking, so it remains available when you view the shipment.',
      },
      {
        question: 'How do I reset my password?',
        answer:
          'Use Forgot password on the sign-in page. BOL sends a single-use reset link to the email on the account. If the email does not arrive, check your spam folder and contact support.',
      },
      {
        question: 'Can I sign in with Google?',
        answer:
          'Yes, Google sign-in is available for shipper and provider accounts. If you registered with an email and password, you can continue using that method or sign in with Google using the same email address where the account allows it.',
      },
    ],
  },
  {
    id: 'operations',
    title: 'Cancellations, issues and support',
    description: 'What to do when plans change or something goes wrong.',
    items: [
      {
        question: 'How do I cancel a booking?',
        answer:
          'While a booking is still eligible, open it from My shipments and choose Cancel shipment. Once a parcel has been picked up, the provider controls the shipment and you should contact them directly. Any cancellation or failure-to-collect charge is set by the provider.',
      },
      {
        question: 'How do I report a problem with a shipment?',
        answer:
          'Open the shipment in your customer dashboard and choose Report issue. Select delayed, missing, damaged or other, add a description and submit it. The report is attached to the shipment for the provider and BOL support to review.',
      },
      {
        question: 'Who do I contact first?',
        answer:
          'Contact the provider first for anything happening to the parcel: pickup delays, delivery timing, damage or a missing item. The provider has the operational details. BOL support can step in when the provider cannot resolve the issue or when the problem is with the platform itself.',
      },
      {
        question: 'How do I contact BOL support?',
        answer:
          'Email hello@basedonlogistics.com or use the support section in your dashboard. Include the tracking code, the provider name and a short description of the issue so the team can find the shipment quickly.',
      },
      {
        question: 'Is there a BOL mobile app?',
        answer:
          'BOL is a responsive web app that can be installed to your home screen from the browser where the install prompt is available. There is no separate app-store download at this time.',
      },
    ],
  },
]

export const HOME_FAQ_QUESTIONS = [
  'What is BOL?',
  'Do I need an account to use BOL?',
  'Are the prices on the search page live?',
  'What happens after I submit a booking request?',
  'Who is responsible for a damaged or missing item?',
]

/**
 * Questions shown in the FAQ block on the provider landing page.
 * Only answers that reflect shipped functionality belong here.
 */
export const PROVIDER_FAQ_QUESTIONS = [
  'How does a logistics company join BOL?',
  'What do I need before I can receive bookings?',
  'How do zone routes work?',
  'Can I choose the final price when I accept a request?',
  'How do drivers receive assignments?',
  'Can I have more than one branch or team member?',
  'How much does BOL cost?',
  'Is the delivery fee paid to BOL?',
  'Does BOL verify my business documents automatically?',
  'Can I cancel or change my plan?',
]
