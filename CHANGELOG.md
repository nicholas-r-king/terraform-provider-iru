<!-- SPDX-License-Identifier: MPL-2.0 -->

# Changelog

## 0.2.0-alpha.2

First release since 0.1.0-alpha.1; 0.2.0-alpha.1 was tagged but never published.

### Added

- `iru_blueprint_library_items` data source: lists the Library Items in a Blueprint, including Assignment Maps, for use in `check` blocks.
- Data sources for Custom Script, Custom Profile, Custom App, In-House App and ADE integration configuration, and `iru_library_item_statuses` for per-device install status.
- `tags` on `iru_ade_device_settings`.

### Changed

- Destroying an `iru_blueprint` or `iru_ade_integration` is refused, because it would affect enrolled devices. Use `prevent_destroy` and remove the resource from state to stop managing it.
- New Blueprints are Assignment Maps; creating classic Blueprints is refused.
- `file_key` on Custom Apps and In-House Apps, and `email` and `phone` on ADE integrations, are now sensitive. Outputs that expose them must be marked `sensitive = true`.
- Leading whitespace in scripts is now reported as drift. Match the content Iru returns when importing.
- Clearing an existing remediation script is refused, because Iru rejects it.
- Read failures and partial writes keep the existing state instead of discarding it.
- Shorter documentation and schema descriptions.

### Removed

- `iru_blueprint_library_item_assignment`, which was never published. It only supported classic Blueprints, which Iru converted to Assignment Maps on April 1, 2026.

## 0.1.0-alpha.1

First public prerelease.

- Resources: `iru_custom_script`, `iru_custom_profile`, `iru_custom_app`, `iru_in_house_app`, `iru_tag`, `iru_blueprint`, `iru_blueprint_routing`, `iru_ade_integration`, `iru_device_settings`, `iru_ade_device_settings` and `iru_device_note`.
- Data sources: `iru_blueprint`, `iru_library_item`, `iru_inventory`, `iru_blueprint_routing`, `iru_blueprint_templates`, `iru_ade_public_key`, `iru_device`, `iru_ade_device` and `iru_user`.
- Custom App and In-House App installers upload from local files, verified against `source_sha256`.
- The ADE server token is write-only and never stored in state.
