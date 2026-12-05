---
title: Product images in object storage
description: Product images live in object storage behind the CDN, and the database keeps only their keys.
status: accepted
body-hash: e7a2dd1f0e644b8863a62da3716bc6eae5e2d3b7b0e497cc671247d70dca862b
---

## Context

A product has 1 to 12 images, uploaded by @actor:merchant at up to 10 MB each, and the storefront shows
them at four sizes: thumbnail (160 px), listing (480 px), product page (1200 px) and zoom (2400 px). The
catalog holds about 6,000 products, so roughly 40,000 originals and 50 GB. Storing image bytes in
PostgreSQL would have doubled the size of the nightly backup and put image traffic on the database.

## Decision

Product images live in an S3-compatible object storage bucket served through the CDN; the database
keeps only their keys and metadata.

- An image's key is `products/<product_id>/<sha256 of the file>.<ext>`, so the same file uploaded twice
  is stored once and a changed image gets a new key and a new URL.
- The `catalog.product_image` row keeps the key, the width and height of the original, the alt text,
  and the position among the product's images.
- Accepted formats are JPEG, PNG and WebP, up to 10 MB and 6,000 px on the longer side; anything else
  is refused at upload.
- Uploads go from the back office straight to the bucket with a pre-signed URL valid for 10 minutes;
  the catalog records the key only after it has checked the object exists and has an accepted type.
- The four display sizes are produced by the CDN's image transformation from the original and cached
  with a one-year lifetime, which is safe because keys never change content.
- Removing an image deletes its row at once; the object is deleted by a weekly job only when no row
  references it and it is older than 30 days.

## Alternatives

- **Image bytes in PostgreSQL.** Rejected: bloats backups, and every image request would reach the
  database.
- **Images on the application servers' disk.** Rejected: blue-green deploys replace those servers, and
  several instances would need a shared file system.
- **Pre-generating all sizes at upload.** Rejected: four extra files per image and a reprocessing job
  every time a size changes; the CDN transformation does it on first request.

## Consequences

- The database and its backups stay small; image traffic never reaches the origin after the first hit.
- Object storage is a second place with data, with its own versioning kept for 30 days.
- An image is only as available as the bucket and the CDN; a broken key shows a placeholder image.
