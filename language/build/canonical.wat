;; This build of Ruby has a bridge to JavaScript, which needs a program round it
;; to number the Ruby values it hands out. Here a value's number is the value.
(module
  (func (export "resource_new_rb-abi-value") (param i32) (result i32) (local.get 0))
  (func (export "resource_get_rb-abi-value") (param i32) (result i32) (local.get 0))
  (func (export "resource_drop_js-abi-value") (param i32)))
