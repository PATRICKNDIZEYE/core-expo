# YoGuide Platform — Basic Feature Guide

Last verified against the codebase: 24 July 2026

## 1. What the system is

YoGuide is a digital platform for managing an exhibition and helping visitors
navigate it. It connects two applications:

1. **Expo Hub** (`expo.yoguide.africa`) — the public expo website, exhibitor
   registration and self-service panel, administrator console, digital business
   cards, payments, lead capture and public data APIs.
2. **yoExpoGuide** (`ritf.yoguide.africa`) — the visitor-facing interactive map,
   directory, walking directions, exhibitor catalogues, yoInfo content and expo
   assistant.

Expo Hub is the source of truth for approved exhibitors and their content. The
visitor guide loads that live catalogue and places it on the matching stands in
the map.

The software can separate data by expo. RITF is the main current visitor
experience; the code also retains support for additional expos such as
AgriShow.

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
- Generates a stand QR/share view with copy-link and native phone sharing.

### Wishlist

- Visitors can save or remove products from a personal wishlist.
- The wishlist is stored locally in the browser so it survives closing and
  reopening the guide on the same device.

### yoInfo

- Opens from the floating yoInfo button.
- Provides expo stories, visitor tips and editorial content in a magazine-style
  reader.
- Includes live offers created by approved exhibitors in Expo Hub.
- Offer cards can contain an image, badge, colour, validity date and a link back
  to the exhibitor's stand.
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

- Expo homepage and expo selection.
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
- A registration link can preselect an expo and an available stand.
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

- Shows approval status and assigned/reserved stand.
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
- Logo and ordered banner/gallery images.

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

- Shows the listing fee, payment status and receipt/reference details.
- Supports Mobile Money and card payment initiation through the configured
  payment provider.
- Supports RITF full-season and weekly access plans in the current interface.
- Successful payment automatically approves a profile that was still pending.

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
- Create, publish and edit programme events/sessions.
- Review and remove public event registrations.

### Expo settings and reporting

- Configure expo name, short name, tagline, venue, map destination, dates and
  listing fee.
- Switch between expo datasets when more than one expo is enabled.
- View aggregate visitor analytics and a real-time event stream.

## 9. How the two applications work together

1. An exhibitor registers and completes their profile in Expo Hub.
2. An administrator reviews the exhibitor and assigns a stand.
3. Approval publishes the full catalogue through the public exhibitor API.
4. yoExpoGuide loads the approved profile and overlays it on the matching map
   stand.
5. Visitors can browse products, request directions, save the contact, share a
   lead or scan the exhibitor's QR code.
6. Expo Hub records leads and analytics for the exhibitor and administrator.

The two applications match records by expo and stand code. A stand code must be
the same in Expo Hub and the visitor map for the catalogue and directions to
open in the correct place.

## 10. Operational and security basics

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

## 11. Current feature boundary

This document describes capabilities implemented in the current codebase. In
particular:

- yoInfo is active for editorial content and approved exhibitor offers.
- yoDeals is branded and visible but remains a coming-soon feature.
- RITF has the venue-aware GPS and satellite experience.
- Additional expos are supported by the data model and build system, but their
  map detail and enabled features may differ from RITF.
