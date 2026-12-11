data "iru_blueprint_library_items" "production" {
  blueprint_id = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
}

check "production_membership" {
  assert {
    condition = data.iru_blueprint_library_items.production.library_item_ids == toset([
      "11111111-2222-4333-8444-555555555555",
    ])
    error_message = "The production Blueprint's Library Item membership differs from the expected set."
  }
}
