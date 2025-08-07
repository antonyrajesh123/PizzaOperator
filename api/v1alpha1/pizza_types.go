package v1alpha1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type PizzaSpec struct {
    Toppings []string `json:"toppings,omitempty"`
    Size     string   `json:"size,omitempty"`
    Replicas int32    `json:"replicas,omitempty"`
}

type PizzaStatus struct {
    ReadyReplicas int32 `json:"readyReplicas,omitempty"`
}

type Pizza struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`
    Spec              PizzaSpec   `json:"spec,omitempty"`
    Status            PizzaStatus `json:"status,omitempty"`
}
