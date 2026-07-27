# RITF YoGuide — Features and Workflow Guide

Last verified against the codebase: 24 July 2026

## 1. What the system is

YoGuide is the digital platform for operating RITF and helping visitors navigate
the Gikondo Expo Grounds. It connects two applications:

1. **Expo Hub** (`expo.yoguide.africa`) — the public expo website, exhibitor
   registration and self-service panel, administrator console, digital business
   cards, payments, lead capture and public data APIs.
2. **yoExpoGuide** (`ritf.yoguide.africa`) — the visitor-facing interactive map,
   directory, walking directions, exhibitor catalogues, yoInfo content and expo
   assistant.

Expo Hub is the source of truth for approved exhibitors and their content. The
RITF visitor guide loads that live catalogue and places it on the matching
stands in the map.

This document deliberately treats **RITF as the only operational expo**. It is
written for the team running RITF, exhibitors using the RITF client panel and
visitors using the RITF guide.

## 2. Who uses it

| User | Main capabilities |
| --- | --- |
| Visitor | Browse the map and directory, find stands and facilities, get walking directions, view catalogues, save products and contacts, share a lead, read yoInfo and use the expo assistant. |
| Exhibitor/client | Register, manage a public business profile and catalogue, publish offers, obtain a QR/business card, receive leads, view analytics and manage payment/account details. |
| Expo administrator | Approve and manage exhibitors, assign stands, impersonate an exhibitor for support, manage the venue plan, payments, sponsors, promotions, offers, programme and reporting. |

## 3. Visitor map and guide

### Interactive venue map

- Displays the expo floor plan, zones, stands, entrances/exits and useful
  facilities.
- Supports touch gestures, panning, zooming, reset and stand highlighting.
- Lets a visitor switch between the illustrated plan and a MapLibre satellite
  view for RITF.
- Marks only the RITF main entrance as the default route origin. The other
  configured gate is treated as an exit.
- Includes a list view for visitors who prefer browsing names and categories
  instead of the map.

### On-site position and walking directions

- Routes visitors through the mapped pedestrian corridors rather than drawing
  a straight line across buildings.
- Provides distance and estimated walking time to stands and facilities.
- Shows useful places passed along the route when available.
- Supports guided, multi-stop expo journeys with a “next stop” flow.
- Before an eligible GPS fix, directions start at the main entrance.
- The visitor's “You” marker appears only when the device is close to the RITF
  venue and the GPS reading is sufficiently accurate.
- Raw GPS coordinates remain on the visitor's device.

### Search and discovery

- Searches exhibitors by business name, category, stand and product.
- Ranks relevant product matches so a visitor can find what a stand sells, even
  when they do not know the exhibitor's name.
- Browses stands by category and shows nearby places and expo facilities.
- Opens deep links such as a specific stand or immediate directions from QR
  codes and shared URLs.

### Exhibitor storefronts and product catalogues

- Shows the approved exhibitor's name, logo, tagline, description, stand,
  contact details, business hours, location, gallery and social links.
- Displays products with descriptions, prices and the first available product
  image directly in catalogue lists.
- Opens a detailed product view with its images and information.
- Shows current exhibitor offers and promotions.
- Lets visitors call, open WhatsApp, visit a website, save the exhibitor contact
  and share the stand.
- Visitor sharing sends a direct storefront URL through copy-link or the native
  share sheet; printed booth QR signage remains a separate exhibitor tool.

### Wishlist

- Product pages use an **Ask at stand** action that starts indoor directions to
  the exhibitor; the visitor guide does not maintain a wishlist.

### yoInfo

- Opens from the floating yoInfo button.
- Provides Expo news, visitor tips and editorial content in a vertically
  scrolling, full-screen feed on mobile.
- Includes live offers created by approved exhibitors in Expo Hub.
- Organisers can publish independent news with a headline, summary, full story,
  image, category, source link, publication time and draft/live status.
- Offer cards can contain an image, badge, colour, validity date and a link back
  to the exhibitor's stand.
- News cards use **Read more** and can link to the credited source; only deal
  cards use **Visit stand**.
- Hidden, expired or deleted offers are not shown publicly.

### Expo assistant

- Answers questions about real exhibitors, products, stands, zones, facilities
  and the programme.
- Can open a stand or start directions to a matching destination.
- Uses the guide's own expo data so its answers remain grounded in available
  information.

### Visitor language and presentation

- Supports English, Kinyarwanda and French in the RITF visitor guide.
- Includes a welcome screen, expo dates/countdown, organiser information,
  sponsor placements and responsive mobile-first controls.
- **yoDeals currently opens a branded “coming soon” screen.** It is visible in
  the interface but is not yet a live marketplace.

## 4. Public Expo Hub website

The public expo website provides:

- RITF homepage and event information.
- Public exhibitor/stand directory and individual stand pages.
- Search by stand or exhibitor.
- Public venue map and compact booth cards.
- Sponsors and expo information pages.
- Programme, live sessions and individual event pages.
- Public event registration, including capacity-aware registration records.
- Printable stand QR signage.
- Responsive layouts and language selection.

Older unscoped links such as `/stands` or `/map` redirect to their RITF
equivalents so previously printed QR codes and bookmarks continue working.

## 5. Registration and account access

- Businesses can register with their representative name, business name, phone,
  country, optional email and password.
- A registration link can preselect RITF and an available stand.
- Claiming an available stand reserves it until an administrator reviews the
  application.
- Accounts support phone/email login and verification flows where applicable.
- Exhibitor and administrator areas are role-protected.
- Exhibitors can change their password and use a confirmation flow to delete
  their account.

## 6. Digital business cards

Each approved exhibitor receives a short, shareable URL such as:

`https://expo.yoguide.africa/edupoto`

The one-screen digital card can show:

- The yoInfo magenta brand palette, led by `#C1027D`.
- Business logo, name, tagline, category and description.
- Phone, WhatsApp, email, required business location and website.
- Instagram, Facebook, X and TikTok links.
- One-tap call, message, email, map and website actions.
- Downloadable vCard contact file for the phone's address book.
- A QR-code back side for in-person sharing.
- Sharing through WhatsApp, SMS, email, the native share sheet or copied link.
- A compact flag-based switcher for Kinyarwanda, English and French.
- yoInfo branding in the “Powered by” footer.

### Sharing visitor details with an exhibitor

The “Share yours” action lets a visitor send their name plus a phone number or
email to the exhibitor. The visitor chooses a clear purpose:

- Call me.
- Book an appointment.
- Request a quote.
- Send the catalogue.
- I want to buy.
- Discuss a partnership.
- Other, with a custom note.

Submissions become leads in the exhibitor panel. The public endpoint validates
the data and is rate-limited to reduce automated abuse.

## 7. Exhibitor/client panel

### Dashboard

- Shows listing approval and separately confirmed map-location status.
- Shows payment status without blocking an administrator-approved profile.
- Displays leads, views, sessions, direction requests and tracked events.
- Includes a guided completion checklist for description, contact, location,
  logo, products, offers and gallery photos.

### Business profile

Exhibitors can edit:

- Business name, tagline and description.
- Category and subcategory.
- Phone, WhatsApp, email, website and business hours.
- Required location.
- Instagram, Facebook, X and TikTok.
- Logo and ordered banner/gallery images. Banner uploads open a mobile-friendly
  16:9 crop editor with drag and zoom controls, export at 1600×900, and become
  the current banner while the previous banner remains in the gallery.

### Product catalogue

- Create, edit and delete products.
- Add descriptions, prices and display order.
- Upload multiple product images and remove individual images.
- Define product variants and variant prices.
- The visitor guide uses the first product image as the catalogue thumbnail.

### Offers

- Create, edit and delete offers.
- Add detail text, a promotional image, badge, visual accent and validity date.
- Approved exhibitors' active offers flow into yoInfo automatically unless an
  administrator hides them.

### QR code and business card

- View the QR code for the exhibitor's short digital-card URL.
- Copy the link or open the printable stand-sign version.
- The QR destination follows the business profile rather than being limited to
  a physical stand page.

### Leads

- View visitor name, phone, email, selected intent, optional note and date.
- Filter by lead intent.
- Sort newest first, oldest first or by intent.
- Click phone numbers and email addresses to follow up quickly.
- View total leads and leads received during the last 30 days on the dashboard.

### Analytics

- Views, sessions, direction requests and total tracked events for the last 30
  days.
- Daily event and session breakdown.

### Payments

- Shows the selected package, payment status and receipt/reference details.
- Supports Mobile Money and card payment initiation through the configured
  XentriPay merchant account.
- Supports the six RITF 2026 exhibitor packages as one-time, server-priced
  purchases.
- Only a final XentriPay SUCCESS response approves a profile that was pending.

### Publication rule

**Administrator approval is the publication gate.** Once an exhibitor is
approved, their full public profile, images, products and active offers are
available even if payment has not yet been completed. Payment is tracked and
shown separately; it does not hide a profile that an administrator explicitly
approved.

## 8. Administrator console

### Overview and live activity

- Dashboard summary of approved, pending and total exhibitors.
- Booth and payment statistics.
- Recent activity and live analytics feed.

### Exhibitor management

- Review pending and approved businesses.
- Approve or revoke public visibility.
- Assign or reassign a stand.
- Enter an exhibitor's panel through impersonation to help update their profile,
  catalogue or other settings.
- Stop impersonation and return to the administrator account safely.

### Booth and venue management

- Filter and manage the booth inventory and availability status.
- Assign exhibitors from either the list or the visual plan.
- Inspect occupancy and status on a colour-coded floor plan.
- Pan, zoom and use a fullscreen view.
- Move and resize booths with automatic saving to a 0.5-metre grid.
- Edit and preview the underlying floor-plan specification.

### Commercial and content management

- Review payment attempts and filter successful, pending or failed payments.
- Manage sponsors, tiers, logos, websites and display order.
- Create and remove promoted exhibitor placements.
- Review, edit, hide, show or delete exhibitor offers.
- Create, schedule, publish, edit or delete yoInfo editorial news.
- Create, publish and edit programme events/sessions.
- Review and remove public event registrations.

### Expo settings and reporting

- Configure the RITF name, short name, tagline, venue, map destination, dates and
  listing fee.
- View aggregate visitor analytics and a real-time event stream.

## 9. RITF workflow at a glance

The normal operating flow is:

1. Platform administrators prepare the RITF visitor-guide settings, venue plan,
   stands, sponsors and programme.
2. A business creates a YoExpoGuide visibility account. This does not register
   the business with RITF or reserve a stand.
3. The business verifies its account and enters the business panel.
4. The exhibitor completes its required profile, location, gallery, products
   and offers.
5. An administrator reviews the business and records stand information only
   after that information has been confirmed through the separate official
   RITF process.
6. Approval publishes the business listing. The RITF visitor map shows it only
   when separately confirmed stand data exists. Payment remains separate from
   official RITF participation and stand fees.
7. The exhibitor downloads or prints its QR code and shares its short digital
   business-card link.
8. Visitors find the stand, browse products, get directions, save the contact
   and share their own details.
9. Leads and analytics appear in the exhibitor panel; aggregate activity appears
   in the administrator console.
10. The organiser moderates offers, maintains the programme and handles support
    throughout the exhibition.

## 10. Statuses and publication gates

The system separates account access, business approval, stand assignment and
payment. They are related, but they are not the same status.

### Exhibitor status

| Status | Meaning | Public result |
| --- | --- | --- |
| Pending | The business exists but has not been approved by an administrator. | Name-only map data may exist, but the full profile, card and catalogue are not public. |
| Approved | An administrator approved the business, or a successful payment approved a still-pending business automatically. | Full profile, gallery, products, active offers and business card are public. |
| Revoked | An administrator removed approval. | Public profile and business card stop resolving until reapproved. |

### Stand status

| Status | Meaning | Required action |
| --- | --- | --- |
| Available | No YoExpoGuide business listing is attached. This does not represent official RITF availability. | Wait for separately confirmed stand information. |
| Reserved | Legacy or pending map-placement data requiring verification. It is not an official reservation. | Verify against separately confirmed stand information, then assign or clear it. |
| Assigned | Separately confirmed stand information has been recorded in YoExpoGuide. | The stand can display the approved business in the public guide. |
| Blocked | Deliberately unavailable for allocation. | Administrator must change the status before it can be assigned. |

Two important rules:

- Approving a business does not assign or reserve a stand. The administrator
  records a map location only after separate official stand confirmation.
- Assigning a stand does not by itself publish a pending business. The business
  must also be approved.

### Payment status

| Status | Meaning |
| --- | --- |
| Pending | A payment was started and is awaiting a provider result. |
| Successful | The payment completed; a pending profile is approved automatically. |
| Failed | The attempt did not complete and can be retried. |

An administrator can approve a business before payment. That approval remains
enough to publish the full catalogue.

## 11. Exhibitor onboarding workflow

### A. Creating a YoExpoGuide visibility account

1. The business opens the YoExpoGuide visibility-account page.
2. It enters the contact person's name, business name, country, phone or email,
   and a password.
3. If an email is supplied, the user completes email verification with a
   one-time code. A phone-only account is verified immediately in the current
   flow.
4. The system creates the exhibitor account and a short profile slug.
5. The exhibitor signs in and completes the profile checklist.
6. An administrator may add separately confirmed official stand information when available.

### B. Stand allocation boundary

Public signup never reserves or assigns an RITF stand. The map may link to the
generic YoExpoGuide visibility form, but ignores any booth parameter. Stand
allocation is handled separately by the RITF organisers; an Expo Hub
administrator records only stand information that has already been confirmed.

### C. Administrator review checklist

Before approval, the administrator should confirm:

- Business name and representative are legitimate.
- Phone or email is usable.
- Business category is correct.
- Required location is present.
- Logo, description and gallery are suitable for public display.
- Products and prices are credible and product images are appropriate.
- The requested or assigned stand is correct.
- Offers do not contain misleading or prohibited claims.

The administrator can impersonate the exhibitor to help correct profile or
catalogue information, then stop impersonation and return to the admin account.

## 12. Profile and catalogue publication workflow

1. The exhibitor opens **My Profile** and adds the company information, contact
   channels, required location, logo, social links and gallery/banner images.
2. The exhibitor opens **Products** and creates catalogue items with names,
   descriptions, prices, variants and images.
3. The first ordered product image becomes the thumbnail shown in catalogue
   lists.
4. The exhibitor checks the dashboard completion checklist.
5. The administrator approves the exhibitor.
6. Expo Hub's public catalogue API exposes the approved profile, regardless of
   payment status.
7. The RITF guide fetches that data and overlays it on the matching stand code.
8. Public responses are briefly cached, so a fresh approval or edit can take up
   to roughly two minutes to appear everywhere.

If the wrong storefront appears on a stand, first compare the stand code in the
admin console with the stand code in the RITF map. The codes are the join key
between both applications.

## 13. Business-card and QR workflow

1. Approval activates the exhibitor's short card URL, for example
   `https://expo.yoguide.africa/edupoto`.
2. The exhibitor opens **My QR** to preview the QR and copy the card link.
3. The organiser or exhibitor can open the printable stand-sign version.
4. A visitor scans the QR and receives a one-screen contact card.
5. The visitor can switch between Kinyarwanda, English and French using the
   flag menu.
6. The visitor can call, open WhatsApp, email, open the location, visit the
   website, save a vCard or share the card.
7. The visitor can flip the card to show its QR to someone else.

The QR points to the business slug, not only to a physical stand. The same card
can therefore continue to represent the business if its stand information is
updated.

## 14. Lead collection and follow-up workflow

1. A visitor opens an approved exhibitor's storefront or business card.
2. The visitor chooses **Share yours**.
3. The visitor enters a name and at least one contact method: phone or email.
4. The visitor chooses an intent such as call, appointment, quotation,
   catalogue, purchase or partnership. “Other” requires a custom message.
5. After a successful share, the visitor's name, phone and email are remembered
   on that device and prefilled on future lead forms. Request-specific intent
   and notes are deliberately not reused for another business.
6. Expo Hub validates and rate-limits the submission, then stores it against the
   correct exhibitor.
7. The exhibitor sees the new lead under **My Leads** and in the dashboard lead
   count.
8. The exhibitor filters or sorts leads by intent and follows up by phone or
   email.
9. The exhibitor uses the 30-day count to monitor recent demand.

The system records the lead; it does not automatically contact the visitor on
the exhibitor's behalf. Follow-up remains the exhibitor's responsibility.

## 15. Offer and yoInfo workflow

### Deal-first QR acquisition workflow

The public campaign link is `https://expo.yoguide.africa/deal`. A printable,
resolution-independent QR for that exact link is available at
`https://expo.yoguide.africa/deal/qr.svg`.

1. A prospective exhibitor scans the campaign QR and lands on the RITF deal
   composer. No account is required at this point.
2. They enter their business name, deal headline and optional artwork, details,
   badge, card colour and expiry date. On phones they can use the camera, crop
   the artwork to the correct card shape and preview the result before saving.
3. Expo Hub validates and rate-limits the public submission, then stores it as
   a private seven-day draft. Draft tokens are unguessable UUIDs.
4. The confirmation page shows the completed deal first, then asks the person
   to create their free exhibitor account. The deal data is carried into the
   registration link, so it is not typed again.
5. When registration creates the RITF exhibitor profile, Expo Hub atomically
   turns the single-use draft into that profile's first offer.
6. A person who already has an exhibitor account can log in, return to the same
   saved page and add the deal to their existing account instead.
7. The draft itself is never public. The resulting offer follows the normal
   approval, moderation and expiry rules below.

The funnel is intentionally RITF-only while the organiser console is operating
in RITF-only mode. A standard yoInfo offer has no per-offer fee. If the user
selects Kigali Today boost services, the saved-deal page collects that separate
payment before the account step.

### Media boost extension

The deal composer lets the client request additional distribution after writing
the offer.

- The available destinations are **KT Press**, **KT Radio**, **Kigali Today**
  and **all our social channels**.
- The interface uses independent checkboxes for the four destinations.
- Selected channels are saved with the private draft and become a boost request
  attached to the offer when the exhibitor account is created.
- The author identifies the language in which the post was written, then chooses
  one or more broadcast languages from **English**, **French** and
  **Kinyarwanda**. The delivery workflow must create the requested language
  versions rather than changing the author's original text.
- Sending the request creates a pending boost request for organiser follow-up.

A selected media package opens the same focused checkout used by Expo Hub
visibility packages. The amount is frozen server-side and the customer can pay
by Rwandan Mobile Money or bank card. Only a provider-confirmed payment enters
the Kigali Today fulfilment queue.

Kigali Today operators have a restricted **/kt** workspace rather than
organiser access. It includes:

- paid-request, scheduled, completed and pending-payment totals;
- search by business, payer, phone or offer headline;
- service and delivery-status filters;
- the submitted artwork and complete customer brief;
- payer contact and payment reference;
- a Kigali-time schedule, internal hand-off note and publication-proof link;
- an audit event for every delivery-status change.

Once the draft is attached to the exhibitor account, the offer screen shows the
current KT delivery status, schedule and publication link to the customer.

1. An exhibitor creates an offer with a title/body and optional details, image,
   badge, accent colour and expiry date.
2. If the exhibitor is approved and the offer is active, the offer enters the
   public yoInfo feed.
3. The RITF guide refreshes the feed and displays the offer as a yoInfo deal.
4. The visitor can open the deal and continue to the exhibitor's stand.
5. An administrator can edit, hide, show or delete the offer.
6. Expired, hidden or deleted offers disappear from the public feed.

The YoExpoGuide visibility payment is handled at account level, not charged per
offer. Organiser approval is the final public-feed gate. Kigali Today media boosts
are optional, separately paid placements that are reviewed and scheduled by the
media team.

### Editorial news workflow

1. An administrator opens **yoInfo news** in the organiser panel.
2. They enter a headline, card summary, full story, category, image and optional
   credited source link, then choose a publication time and draft/live status.
3. Published stories enter the same feed as exhibitor deals, ordered by
   publication time.
4. The guide renders news with **Read more** and deals with **Visit stand**.
5. The administrator can revise, unpublish or delete the story at any time.

## 16. Visitor journey workflow

1. The visitor opens `ritf.yoguide.africa` and chooses a language.
2. The visitor starts exploring from the welcome screen or opens a stand link
   directly.
3. The visitor searches by exhibitor, product, category or stand, or taps a
   place on the map.
4. The visitor opens a storefront to browse products, offers and contact
   details.
5. The visitor taps **Directions**.
6. Without an eligible location, the route starts at the main entrance.
7. When the visitor is near the grounds and grants accurate GPS access, the
   route starts from the live “You” position and updates when that position
   changes.
8. The visitor follows the mapped walking corridors and can stop navigation at
   any time.
9. The visitor may save products to the local wishlist, save the exhibitor's
   contact or share their own details as a lead.

The satellite view helps a visitor understand the real grounds, while the plan
view remains the primary interface for stand-level navigation.

## 17. Programme and public-event workflow

1. The administrator creates a programme item with title, type, description,
   venue, audience, timing, capacity, optional entry fee and image.
2. The administrator publishes the item.
3. It appears on the public programme and live views at the appropriate time.
4. A visitor opens the event detail page and registers without needing an
   exhibitor account.
5. Expo Hub records registrations and respects the configured capacity.
6. The administrator reviews the event and can remove invalid registrations.
7. The visitor guide and expo assistant can surface live programme information
   when the event data is available to them.

## 18. Payment workflow

1. The exhibitor opens **Payment** and chooses the available RITF plan.
2. The exhibitor selects Mobile Money or card and submits the required phone
   number.
3. Expo Hub creates a payment attempt with a unique reference and sends it to
   the configured provider.
4. The attempt appears as pending while the result is reconciled.
5. On success, Expo Hub records the receipt/reference and approves the profile
   if it was still pending.
6. On failure, the panel explains the status and allows a retry.
7. Administrators monitor all attempts from **Admin → Payments**.

Optional offer-promotion orders follow the same provider flow and payment
methods, but retain their own immutable order total and receipt. Confirmed
orders appear immediately in the restricted Kigali Today workspace.

Payment completion does not assign a stand. Stand assignment remains an
organiser decision.

## 19. Day-to-day administrator workflow

### Before opening each day

- Check Expo Hub and the RITF guide health.
- Review new YoExpoGuide visibility accounts and separately confirmed stand data.
- Confirm that approved exhibitors appear on the correct map stands.
- Review new or edited offers before peak visitor traffic.
- Check programme times and live sessions.
- Confirm sponsor and promotional placements.

### During the exhibition

- Monitor live activity, searches, popular stands and direction requests.
- Help exhibitors using impersonation when they cannot complete an update.
- Resolve stand assignment conflicts from the floor plan.
- Hide inaccurate or expired offers immediately.
- Check pending or failed payment attempts when an exhibitor reports a problem.
- Test a sample printed QR after any major profile or stand change.

### At the end of the day

- Review new leads and overall visitor activity.
- Check that the following day's programme is correct.
- Remove outdated promotions or offers.
- Record unresolved exhibitor, venue or routing issues for the next shift.

## 20. Support and impersonation workflow

1. The administrator confirms which exhibitor needs assistance.
2. From the exhibitor list, the administrator starts impersonation.
3. The interface clearly indicates that the administrator is acting as that
   exhibitor.
4. The administrator makes only the agreed profile, product, offer or account
   changes.
5. The administrator uses **Stop impersonating** immediately after finishing.
6. The administrator verifies the public result on the business card and RITF
   guide.

Impersonation should be used for support, not as a substitute for normal
exhibitor ownership of content.

## 21. How the two applications work together

1. An exhibitor registers and completes their profile in Expo Hub.
2. An administrator reviews the exhibitor and assigns a stand.
3. Approval publishes the full catalogue through the public exhibitor API.
4. yoExpoGuide loads the approved profile and overlays it on the matching map
   stand.
5. Visitors can browse products, request directions, save the contact, share a
   lead or scan the exhibitor's QR code.
6. Expo Hub records leads and analytics for the exhibitor and administrator.

The two applications match RITF records by stand code. A stand code must be the
same in Expo Hub and the RITF visitor map for the catalogue and directions to
open in the correct place.

## 22. Release and verification workflow

### Expo Hub changes

1. Make and review the code or template change.
2. Run the Go test suite, vet checks and a production Linux build.
3. Commit and push the change.
4. Stage the new binary and any changed static assets.
5. Keep a rollback copy of the current production binary.
6. Restart Expo Hub and wait for the health endpoint to pass.
7. Smoke-test the exact public page, API or panel affected by the release.

### RITF visitor-guide changes

1. Make the map, data or interface change in the visitor-guide project.
2. Run TypeScript checks and the RITF route-quality audits when routing changed.
3. Build the RITF production bundle.
4. Deploy the static bundle and restart/reload the static service if required.
5. Test mobile loading, search, one storefront, directions, satellite view and
   the three language options.

### Content-only verification

For an exhibitor content update, no application release is normally needed.
Approve or edit the record in Expo Hub, allow for the short public cache, then
verify the business card and matching RITF stand.

## 23. Operational and security basics

- Mobile-first, responsive public and management interfaces.
- Server-side sessions use opaque tokens; only a hash is stored in the database.
- Passwords use Argon2id hashing.
- Authenticated changes use CSRF protection.
- Production cookies are secure, HTTP-only and SameSite-aware.
- Visitor analytics use an anonymous identifier that is HMAC-protected before
  persistence.
- Uploaded files receive server-generated names and are served read-only.
- Public content is cached briefly for speed; static assets receive longer
  caching.
- A health endpoint is available for deployment and uptime checks.

## 24. Current feature boundary

This document describes capabilities implemented in the current codebase. In
particular:

- yoInfo is active for editorial content and approved exhibitor offers.
- yoDeals is branded and visible but remains a coming-soon feature.
- RITF has the venue-aware GPS and satellite experience.
- This operating guide intentionally excludes non-RITF expo workflows.
