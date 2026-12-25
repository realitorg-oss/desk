package main

import "errors"

// reloadPolicy: the coordination (desk server, desk router) runs on Linux only.
func reloadPolicy() error { return errors.New("the coordination runs on Linux") }
