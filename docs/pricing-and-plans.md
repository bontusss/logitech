# Pricing and plans for logistics companies

What we are working towards, and where the backend is today. Agreed by Nnana, 26 December 2026.

The website (`/for-logistics-businesses#pricing`) and the Terms (sections 9.3, 9.4 and 10) already show these rules. The backend part is not built yet.

## The figures

| | |
| --- | --- |
| Customer BOL brings | 15% commission. BOL pays the Paystack charge. |
| Founding partners (first 20 in Abia) | 10% in the first year, then 12%. |
| Company's own customer, on the company's own link | 0% commission. The company pays the Paystack charge. |
| Customer BOL brought, who comes back on the company's own link | Our commission still applies for 1 year from the first booking BOL brought. |
| Free plan | N0. 100 own-customer bookings a month, 5 riders, 2 branches, 2 staff logins. |
| Business plan | N15,000 a month for the whole company. No limit on own bookings or riders, up to 4 branches. |

- The 100 count starts again every month. Bookings from BOL don't count.
- Warn the company at about 80. Don't block booking number 101. They move to Business the next month.
- Founding partners pay the same N15,000 for Business.

## Where the backend is today

Checked on commit `fc694c9` (24 December 2026).

| What we need | What happens today |
| --- | --- |
| Know if a booking came from BOL search or the company's own link | Both are saved as `booking_page`, so we can't tell them apart. The other rules depend on this one. |
| 0% on the company's own customers | `effectiveCommissionBPS` in `platform_settings.go` only looks at founding or not, so every paid booking is charged. |
| 1 year rule for customers BOL brought | Not there yet. |
| Founding partners move to 12% after the first year | They move to the normal platform rate. |
| Founding first year starts from the first completed booking (Terms, section 10) | `founding_partner_until` counts from approval. |
| Free and Business plans with their limits | Not there yet. |
| "Get Business" button | Opens `/register?mode=company&plan=business`. Sign up ignores `plan`, and there is no step to pay the N15,000. |
| "Become a founding partner" button | Opens `/register?mode=company&founding=1`. Sign up ignores `founding`, so the company has to be marked by hand in admin. |
| Founding partner approval email | Says "the standard platform commission applies" after the period. It should say 12%. |

A good order: save where the booking came from, then 0% and the 1 year rule, then 12%, then the plans.
