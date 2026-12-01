---
name: magento-admin
description: >-
  Working in a Magento 2 admin panel (store admin / merchant admin portal): orders and their
  addresses, shipments and comments; catalog products, configurable products and their
  variants, stock; customers; reviews and ratings; marketing price rules; sales and product
  reports. Covers where things live, how grids, filters and reports behave, and how to save and
  check changes.
kind: execution
profiles: [computer_use, browser_use]
---
The Magento admin keeps state between visits, splits products into parents and variants,
and computes reports only for the filter you apply. Most mistakes come from those three.

## Grids (orders, products, customers, reviews)
- Admin grids remember their last filters, keyword search, columns and page size. On opening a
  grid, look at the "Active filters" bar and the search box; clear filters that you did not set
  ("Clear all") before reading or filtering.
- Filter with the grid's Filters panel or the column filters; the keyword box searches several
  columns loosely. Check the record count above the grid and page through all pages.
- Order statuses are separate values: Pending, Processing, Complete, Closed, Canceled,
  On Hold, Suspected Fraud, Payment Review. Filter by the exact status the task names.

## Products and variants
- A configurable product (e.g. a shirt) has child simple products, one per option combination;
  each child has its own name (usually "Parent-Size-Color"), SKU, quantity and stock status.
  Stock, quantities and "units left" belong to the children: read them from the child rows.
  When reporting products found this way, give the child's name as the grid shows it.
- To change stock: open the product, set Quantity and Stock Status ("Out of Stock" / "In
  Stock") for the relevant item(s) (for a configurable product, in its Configurations section or
  on each child), then Save. "All" of a product means every child.
- A product has two text fields in its Content section: Description (shown in the storefront's
  Details tab) and Short Description (shown near the price at the top of the product page).
  Check what each currently holds before deciding which one the task's wording refers to.
- Adding a colour or size to a configurable product: use the product's Configurations section
  ("Edit Configurations"), select the new attribute value for the sizes the task names, then
  save the product; check the new child rows appear.

## Orders
- Each order has a billing address and a shipping address with separate "Edit" links in the
  Address Information section. Change the one the task names ("delivery address" = shipping).
- Comments / notifications to the customer: the order page's Notes for this Order / Comments
  History, with "Notify Customer by Email" checked when the task says to notify.
- Shipments and tracking numbers: Ship (or open the existing shipment) and add the carrier and
  number. A canceled order cannot be shipped; say so if the task needs that.

## Reviews
- Marketing > All Reviews (and Pending Reviews). Each review has a status (Pending, Approved,
  Not Approved), a nickname, a title and star ratings. Filter by product name, nickname or
  status; the star rating is in the review detail.
- Approving or deleting several reviews: select them in the grid and use Actions, or open each
  one. Check the result list afterwards.

## Marketing price rules
- Catalog Price Rule (Marketing > Catalog Price Rules) changes product prices shown in the
  catalog for chosen customer groups; Cart Price Rule (Marketing > Cart Price Rules) applies a
  discount in the cart at checkout, with or without a coupon. Read both forms' options and use
  the rule type whose conditions and actions can express what the task describes; set every
  value the task gives (name, customer groups, discount type and amount, dates), then Save.

## Reports
- Reports > Sales (Orders, Tax, Shipping, Bestsellers...) and Reports > Products (Views,
  Bestsellers, Low Stock). Set From/To dates, the period ("Day/Month/Year") and, where offered,
  the date type (order created vs updated), then press "Show Report". The page shows nothing
  useful until you do.
- Bestsellers lists products by quantity ordered for each period; with ties, list every tied
  product the question allows.

## Verification
- Grid results were read with only the task's filters active, over all pages.
- After a save, the success message appeared and the edited record shows the new value after
  reopening it.
- Reports were run with the task's exact date range and period.
