package client

import (
	"context"
	"testing"

	helmv2 "github.com/fluxcd/helm-controller/api/v2"
	"github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	cr "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

// TestIsAllHelmReleasesReadyStopsQueryingReadyReleases makes sure a HelmRelease seen
// Ready is not fetched again on later polls, while the pending ones still are.
func TestIsAllHelmReleasesReadyStopsQueryingReadyReleases(t *testing.T) {
	g := gomega.NewWithT(t)

	scheme := runtime.NewScheme()
	g.Expect(helmv2.AddToScheme(scheme)).To(gomega.Succeed())

	newHR := func(name string, status metav1.ConditionStatus) *helmv2.HelmRelease {
		return &helmv2.HelmRelease{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "org-test"},
			Status: helmv2.HelmReleaseStatus{
				Conditions: []metav1.Condition{{Type: "Ready", Status: status, Reason: "Test"}},
			},
		}
	}

	gets := map[string]int{}
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&helmv2.HelmRelease{}).
		WithObjects(newHR("ready", metav1.ConditionTrue), newHR("pending", metav1.ConditionFalse)).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(ctx context.Context, c cr.WithWatch, key cr.ObjectKey, obj cr.Object, opts ...cr.GetOption) error {
				gets[key.Name]++
				return c.Get(ctx, key, obj, opts...)
			},
		}).
		Build()

	ctx := context.Background()
	check := IsAllHelmReleasesReady(ctx, c, []types.NamespacedName{
		{Name: "ready", Namespace: "org-test"},
		{Name: "pending", Namespace: "org-test"},
	})

	for range 3 {
		ready, err := check()
		g.Expect(err).NotTo(gomega.HaveOccurred())
		g.Expect(ready).To(gomega.BeFalse())
	}
	g.Expect(gets).To(gomega.Equal(map[string]int{"ready": 1, "pending": 3}))

	hr := &helmv2.HelmRelease{}
	g.Expect(c.Get(ctx, types.NamespacedName{Name: "pending", Namespace: "org-test"}, hr)).To(gomega.Succeed())
	hr.Status.Conditions[0].Status = metav1.ConditionTrue
	g.Expect(c.Status().Update(ctx, hr)).To(gomega.Succeed())

	ready, err := check()
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(ready).To(gomega.BeTrue())
	g.Expect(gets).To(gomega.Equal(map[string]int{"ready": 1, "pending": 5}))
}
