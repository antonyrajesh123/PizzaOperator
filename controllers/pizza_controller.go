package controllers

import (
    "context"
    "fmt"
    "time"
    corev1 "k8s.io/api/core/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/log"
    foodv1alpha1 "github.com/example/pizza-operator/api/v1alpha1"
)

type PizzaReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

func (r *PizzaReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)
    var pizza foodv1alpha1.Pizza
    if err := r.Get(ctx, req.NamespacedName, &pizza); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    var podList corev1.PodList
    if err := r.List(ctx, &podList, client.InNamespace(req.Namespace), client.MatchingLabels{"app": pizza.Name}); err != nil {
        return ctrl.Result{}, err
    }

    running := int32(len(podList.Items))
    if running < pizza.Spec.Replicas {
        pod := corev1.Pod{
            ObjectMeta: metav1.ObjectMeta{
                Name:      fmt.Sprintf("%s-pod-%d", pizza.Name, time.Now().UnixNano()),
                Namespace: req.Namespace,
                Labels:    map[string]string{"app": pizza.Name},
            },
            Spec: corev1.PodSpec{
                Containers: []corev1.Container{{
                    Name:  "pizza",
                    Image: "busybox",
                    Args:  []string{"sleep", "3600"},
                }},
            },
        }
        if err := ctrl.SetControllerReference(&pizza, &pod, r.Scheme); err != nil {
            return ctrl.Result{}, err
        }
        if err := r.Create(ctx, &pod); err != nil {
            return ctrl.Result{}, err
        }
        logger.Info("Created pod", "pod", pod.Name)
    }

    pizza.Status.ReadyReplicas = running
    _ = r.Status().Update(ctx, &pizza)

    return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
}
