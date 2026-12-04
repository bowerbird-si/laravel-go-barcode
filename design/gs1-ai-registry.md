# GS1 Application Identifiers accepted by GS1-128

The GS1-128 encoder validates every element's value length against this table. An Application Identifier (AI) that is not listed is rejected with an unsupported-identifier error (`CodeError` wrapping `ErrInvalidCode`, reason "unknown application identifier").

Provenance: the accepted set and the length rules were observed on 4 December 2026 by calling the public GS1-128 entry point of `milon/barcode` v13.6.0 with every identifier from `00` to `9999` and reading its public error messages. They agree with the GS1 Application Identifier definitions (format and length) published in the GS1 General Specifications, section 3, which are the normative public source. The data titles are the GS1 data titles as published there. No file of the PHP package is copied here.

A value length of `n` is fixed; a range `a–b` is variable length with a minimum of `a` and a maximum of `b` characters.

| AI | Value length | GS1 data title |
| --- | --- | --- |
| `00` | 18 | Serial Shipping Container Code (SSCC-18) |
| `01` | 14 | Global Trade Item Number (GTIN) |
| `02` | 14 | GTIN of Contained Trade Items |
| `10` | 20 | Batch or Lot Number |
| `11` | 6 | Production Date |
| `12` | 6 | Due Date |
| `13` | 6 | Packaging Date |
| `15` | 6 | Best Before Date |
| `16` | 6 | Sell By Date |
| `17` | 6 | Expiration Date |
| `20` | 2 | Internal Product Variant |
| `21` | 20 | Serial Number |
| `22` | 20 | Consumer Product Variant |
| `235` | 28 | Third Party Controlled, Serialised Extension of GTIN (TPX) |
| `240` | 30 | Additional Item Identification |
| `241` | 30 | Customer Part Number |
| `242` | 6 | Made-to-Order Variation Number |
| `243` | 20 | Packaging Comnponent Number |
| `250` | 30 | Second Serial Number |
| `251` | 30 | Reference to Source Entity |
| `253` | 30 | Global Document Type Identifier (GDTI) |
| `254` | 20 | GLN Extension Component |
| `255` | 25 | Global Coupon Number (GCN) |
| `30` | 8 | Variable Count of Items (variable measure trade item) |
| `37` | 8 | Count of trade items |
| `400` | 30 | Customer's Purchase Order Number |
| `401` | 30 | Global Identification Number for Consignment (GINC) |
| `402` | 17 | Global Shipment Identification Number (GSIN) |
| `403` | 30 | Routing Code |
| `410` | 13 | Ship To/Deliver To Global Location Number |
| `411` | 13 | Bill To/Invoice To Global Location Number |
| `412` | 13 | Purchased From Global Location Number |
| `413` | 13 | Ship For/Deliver For/Forward To Global Location Number |
| `414` | 13 | Identification of a Physical Location - Global Location Number |
| `415` | 13 | Global Location Number of The Invoicing Party |
| `416` | 13 | Global Location Number of The Production or Service Location |
| `417` | 13 | Party GLN |
| `420` | 20 | Ship To/Deliver To Postal Code Within a Single Postal Authority |
| `421` | 12 | Ship To/Deliver To Postal Code With ISO Country Code |
| `422` | 3 | Country of Origin of a Trade Item |
| `423` | 15 | Country of Initial Processing |
| `424` | 3 | Country of Processing |
| `425` | 3 | Country of Disassembly |
| `426` | 3 | Country Covering Full Process Chain |
| `427` | 3 | Country Subdivision of Origin |
| `4300` | 35 | Ship-to / Deliver-to company name |
| `4301` | 35 | Ship-to / Deliver-to contact |
| `4302` | 70 | Ship-to / Deliver-to address line 1 |
| `4303` | 70 | Ship-to / Deliver-to address line 2 |
| `4304` | 70 | Ship-to / Deliver-to suburb |
| `4305` | 70 | Ship-to / Deliver-to locality |
| `4306` | 70 | Ship-to / Deliver-to region |
| `4307` | 2 | Ship-to / Deliver-to country code |
| `4308` | 30 | Ship-to / Deliver-to telephone number |
| `4310` | 35 | Return-to company name |
| `4311` | 35 | Return-to contact |
| `4312` | 70 | Return-to address line 1 |
| `4313` | 70 | Return-to address line 2 |
| `4314` | 70 | Return-to suburb |
| `4315` | 70 | Return-to locality |
| `4316` | 70 | Return-to region |
| `4317` | 2 | Return-to country code |
| `4318` | 20 | Return-to postal code |
| `4319` | 30 | Return-to telephone number |
| `4320` | 35 | Service code description |
| `4321` | 1 | Dangerous goods flag |
| `4322` | 1 | Authority to leave |
| `4323` | 1 | Signature required flag |
| `4324` | 10 | Not before delivery date time |
| `4325` | 10 | Not after delivery date time |
| `4326` | 6 | Release date |
| `7001` | 13 | NATO Stock Number (NSN) |
| `7002` | 30 | UN/ECE Meat Carcasses and Cuts Classification |
| `7003` | 10 | Expiration Date and Time |
| `7004` | 4 | Active Potency |
| `7005` | 12 | Catch Area |
| `7006` | 6 | First Freeze Date |
| `7007` | 12 | Harvest Date |
| `7008` | 3 | Species For Fishery Purposes |
| `7009` | 10 | Fishing Gear Type |
| `7010` | 2 | Production Method |
| `7020` | 20 | Refurbishment Lot ID |
| `7021` | 20 | Functional Status |
| `7022` | 20 | Revision Status |
| `7023` | 30 | Global Individual Asset Identifier (GIAI) of an Assembly |
| `7040` | 4 | GS1 UIC with Extension 1 and Importer index |
| `710` | 20 | National Healthcare Reimbursement Number (NHRN) - Germany PZN |
| `711` | 20 | National Healthcare Reimbursement Number (NHRN) - France CIP |
| `712` | 20 | National Healthcare Reimbursement Number (NHRN) - Spain CN |
| `713` | 20 | National Healthcare Reimbursement Number (NHRN) - Brasil DRN |
| `714` | 20 | National Healthcare Reimbursement Number (NHRN) - Portugal AIM |
| `7240` | 20 | Protocol ID |
| `8001` | 14 | Roll Products - Width/Length/Core Diameter/Direction/Splices |
| `8002` | 20 | Cellular Mobile Telphone Identifier |
| `8003` | 30 | Global Returnable Asset Identifier (GRAI) |
| `8004` | 30 | Global Individual Asset Identifier (GIAI) |
| `8005` | 6 | Price per Unit of Measure |
| `8006` | 18 | Identification of an Individual Trade Item Piece |
| `8007` | 34 | International Bank Account Number (IBAN) |
| `8008` | 12 | Date and Time of Production |
| `8009` | 50 | Optically Readable Sensor Indicator |
| `8010` | 30 | Component/Part Identifier (CPID) |
| `8011` | 12 | Component/Part Identifier Serial Number (CPID Serial) |
| `8012` | 20 | Software Version |
| `8013` | 30 | Global Model Number (GMN) |
| `8017` | 18 | Global Service Relation Number to Identify the Relationship Between an Organisation Offering Services and the Provider of Services |
| `8018` | 18 | Global Service Relation Number to Identify the Relationship Between an Organisation Offering Services and the Recipient of Services |
| `8019` | 10 | Service Relation Instance Number (SRIN) |
| `8020` | 25 | Payment Slip Reference Number |
| `8026` | 18 | Identification of pieces of a trade item (ITIP) contained in a logistic unit |
| `8110` | 70 | Coupon Code Identification for Use in North America |
| `8111` | 4 | Loyalty Points of a Coupon |
| `8112` | 70 | Paperless Coupon Code Identification for Use in North America (AI 8112) |
| `8200` | 70 | Extended Packaging URL |
| `90` | 30 | Information Mutually Agreed Between Trading Partners |
| `91` | 90 | Internal Company Codes |
| `92` | 90 | Internal Company Codes |
| `93` | 90 | Internal Company Codes |
| `94` | 90 | Internal Company Codes |
| `95` | 90 | Internal Company Codes |
| `96` | 90 | Internal Company Codes |
| `97` | 90 | Internal Company Codes |
| `98` | 90 | Internal Company Codes |
| `99` | 90 | Internal Company Codes |
