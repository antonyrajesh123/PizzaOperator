package main

import (
    "os"
    "sigs.k8s.io/controller-runtime/pkg/manager"
)

func main() {
    mgr, _ := manager.New(nil, manager.Options{})
    _ = mgr.Start(nil)
}
