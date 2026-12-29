/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	colourwavev1alpha1 "github.com/sam-omalley/colourwave-operator/api/v1alpha1"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ColourWaveReconciler reconciles a ColourWave object
type ColourWaveReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=colourwave.lizardnode.com,resources=colourwaves,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=colourwave.lizardnode.com,resources=colourwaves/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=colourwave.lizardnode.com,resources=colourwaves/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the ColourWave object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.3/pkg/reconcile
func (r *ColourWaveReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	log.Info("reconciling", "name", req.Name)

	var colourWave colourwavev1alpha1.ColourWave
	if err := r.Get(ctx, req.NamespacedName, &colourWave); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	var replicas int32
	if colourWave.Spec.State == colourwavev1alpha1.StateStopped {
		replicas = 0
	} else {
		replicas = colourWave.Spec.Replicas
	}

	{
		deployment := buildDeployment(colourWave, replicas)
		_, err := controllerutil.CreateOrUpdate(ctx, r.Client, deployment, func() error {
			deployment.Spec = buildDeployment(colourWave, replicas).Spec
			return ctrl.SetControllerReference(&colourWave, deployment, r.Scheme)
		})
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	{
		service := buildService(colourWave)
		_, err := controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
			service.Spec = buildService(colourWave).Spec
			return ctrl.SetControllerReference(&colourWave, service, r.Scheme)
		})
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	{
		// TODO, move into ColourWave CRD
		hostname := colourWave.Name + ".lizardnode.com"

		ingress := buildIngress(colourWave, hostname)
		_, err := controllerutil.CreateOrUpdate(ctx, r.Client, ingress, func() error {
			desired := buildIngress(colourWave, hostname)
			ingress.Spec = desired.Spec
			if ingress.Annotations == nil {
				ingress.Annotations = map[string]string{}
			}
			for k, v := range desired.Annotations {
				ingress.Annotations[k] = v
			}
			for _, k := range retiredIngressAnnotations {
				delete(ingress.Annotations, k)
			}
			return ctrl.SetControllerReference(&colourWave, ingress, r.Scheme)
		})
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ColourWaveReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&colourwavev1alpha1.ColourWave{}).
		Named("colourwave").
		Complete(r)
}

func buildDeployment(cw colourwavev1alpha1.ColourWave, replicas int32) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cw.Name,
			Namespace: cw.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": cw.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app": cw.Name,
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "colourwave",
							Image: "harbor.lizardnode.com/colourwave/app:" + cw.Spec.Version,
							Env: []corev1.EnvVar{
								{Name: "VERSION", Value: cw.Spec.Version},
								{Name: "COLOUR", Value: cw.Spec.Colour},
							},
						},
					},
				},
			},
		},
	}
}

func buildService(cw colourwavev1alpha1.ColourWave) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cw.Name,
			Namespace: cw.Namespace,
		},
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{Port: 8080, TargetPort: intstr.FromInt32(8080), Protocol: corev1.ProtocolTCP},
			},
			Selector: map[string]string{
				"app": cw.Name,
			},
		},
	}
}

// retiredIngressAnnotations are removed from existing Ingresses on every
// reconcile, because each names a Traefik object the cluster does not have:
//   - router.tls.certresolver: TLS comes from a wildcard certificate in
//     Traefik's default TLSStore, and there is no ACME resolver to name, so
//     Traefik logs an error for each router that carries it.
//   - router.middlewares: the operator attaches no Middleware, and a router
//     that names a Middleware which does not exist fails, so the route stops
//     serving.
var retiredIngressAnnotations = []string{
	"traefik.ingress.kubernetes.io/router.tls.certresolver",
	"traefik.ingress.kubernetes.io/router.middlewares",
}

func buildIngress(cw colourwavev1alpha1.ColourWave, hostname string) *networkingv1.Ingress {
	pathType := networkingv1.PathTypePrefix
	return &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cw.Name,
			Namespace: cw.Namespace,
			Annotations: map[string]string{
				"traefik.ingress.kubernetes.io/router.tls": "true",
			},
		},
		Spec: networkingv1.IngressSpec{
			Rules: []networkingv1.IngressRule{
				{
					Host: hostname,
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     "/",
									PathType: &pathType,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: cw.Name,
											Port: networkingv1.ServiceBackendPort{
												Number: 8080,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
