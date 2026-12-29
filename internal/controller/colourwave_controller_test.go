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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	colourwavev1alpha1 "github.com/sam-omalley/colourwave-operator/api/v1alpha1"
)

var _ = Describe("ColourWave Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default", // TODO(user):Modify as needed
		}
		colourwave := &colourwavev1alpha1.ColourWave{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind ColourWave")
			err := k8sClient.Get(ctx, typeNamespacedName, colourwave)
			if err != nil && errors.IsNotFound(err) {
				resource := &colourwavev1alpha1.ColourWave{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: colourwavev1alpha1.ColourWaveSpec{
						Replicas: 1,
						Version:  "0.0.1",
						State:    colourwavev1alpha1.StateRunning,
						Colour:   "#ffffff",
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &colourwavev1alpha1.ColourWave{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance ColourWave")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &ColourWaveReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking the Ingress the operator built")
			ingress := &networkingv1.Ingress{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, ingress)).To(Succeed())
			Expect(ingress.Annotations).To(HaveKeyWithValue("traefik.ingress.kubernetes.io/router.tls", "true"))
			for _, k := range retiredIngressAnnotations {
				Expect(ingress.Annotations).NotTo(HaveKey(k))
			}
		})

		It("should remove retired annotations from an existing Ingress", func() {
			controllerReconciler := &ColourWaveReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			By("adding the retired annotations and one the operator does not own")
			ingress := &networkingv1.Ingress{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, ingress)).To(Succeed())
			ingress.Annotations["traefik.ingress.kubernetes.io/router.tls.certresolver"] = "myresolver"
			ingress.Annotations["traefik.ingress.kubernetes.io/router.middlewares"] = "kube-system-cors-policy@kubernetescrd"
			ingress.Annotations["example.com/unrelated"] = "kept"
			Expect(k8sClient.Update(ctx, ingress)).To(Succeed())

			By("reconciling again")
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, typeNamespacedName, ingress)).To(Succeed())
			Expect(ingress.Annotations).NotTo(HaveKey("traefik.ingress.kubernetes.io/router.tls.certresolver"))
			Expect(ingress.Annotations).NotTo(HaveKey("traefik.ingress.kubernetes.io/router.middlewares"))
			Expect(ingress.Annotations).To(HaveKeyWithValue("traefik.ingress.kubernetes.io/router.tls", "true"))
			Expect(ingress.Annotations).To(HaveKeyWithValue("example.com/unrelated", "kept"))
		})
	})
})
