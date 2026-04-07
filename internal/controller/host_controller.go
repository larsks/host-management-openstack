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
	"time"

	"github.com/go-logr/logr"
	"github.com/gophercloud/gophercloud/v2/openstack/baremetal/v1/nodes"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/osac-project/host-management-openstack/pkg/ironic"
	osacopenshiftiov1alpha1 "github.com/osac-project/osac-operator/api/v1alpha1"
)

const hostManagementClass = "openstack"

// HostReconciler reconciles Host CRs for power management via Ironic.
type HostReconciler struct {
	client.Client
	Scheme       *runtime.Scheme
	IronicClient *ironic.Client
}

// +kubebuilder:rbac:groups=osac.openshift.io,resources=hosts,verbs=get;list;watch
// +kubebuilder:rbac:groups=osac.openshift.io,resources=hosts/status,verbs=get;update;patch
func (r *HostReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	host := &osacopenshiftiov1alpha1.Host{}
	if err := r.Get(ctx, req.NamespacedName, host); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !host.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}

	node, err := r.checkHostManaged(ctx, host, log)
	if err != nil {
		return ctrl.Result{RequeueAfter: 15 * time.Second}, nil
	}
	if node == nil {
		return ctrl.Result{}, nil
	}

	r.reconcilePower(ctx, host, node, log)

	node, err = r.IronicClient.GetNode(ctx, host.Spec.ExternalID)
	if err != nil {
		log.Error(err, "failed to refresh node after power reconciliation")
		return ctrl.Result{RequeueAfter: 15 * time.Second}, nil
	}

	if err := r.syncHostStatus(ctx, host, node); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: 60 * time.Second}, nil
}

func (r *HostReconciler) checkHostManaged(ctx context.Context, host *osacopenshiftiov1alpha1.Host, log logr.Logger) (*nodes.Node, error) {
	if host.Spec.ExternalID == "" {
		log.Info("Host skipped", "reason", "spec.externalID not set")
		return nil, nil
	}

	if host.Spec.HostManagementClass != hostManagementClass {
		log.V(1).Info("Host skipped", "reason", "hostManagementClass mismatch", "want", hostManagementClass, "got", host.Spec.HostManagementClass)
		return nil, nil
	}

	if r.IronicClient == nil {
		log.Info("Host skipped", "reason", "Ironic client not configured")
		return nil, nil
	}

	node, err := r.IronicClient.GetNode(ctx, host.Spec.ExternalID)
	if err != nil {
		log.Error(err, "failed to get Ironic node", "nodeID", host.Spec.ExternalID)
		return nil, err
	}
	log.V(1).Info("Ironic node", "nodeID", host.Spec.ExternalID, "power_state", node.PowerState)
	return node, nil
}

func (r *HostReconciler) reconcilePower(ctx context.Context, host *osacopenshiftiov1alpha1.Host, node *nodes.Node, log logr.Logger) {
	currentlyOn := node.PowerState == "power on"

	if host.Spec.Online && !currentlyOn {
		log.Info("Powering on node", "nodeID", host.Spec.ExternalID)
		if err := r.IronicClient.SetPowerState(ctx, host.Spec.ExternalID, ironic.PowerOn); err != nil {
			log.Error(err, "failed to power on node", "nodeID", host.Spec.ExternalID)
		}
		return
	}

	if !host.Spec.Online && currentlyOn {
		log.Info("Powering off node", "nodeID", host.Spec.ExternalID)
		if err := r.IronicClient.SetPowerState(ctx, host.Spec.ExternalID, ironic.PowerOff); err != nil {
			log.Error(err, "failed to power off node", "nodeID", host.Spec.ExternalID)
		}
		return
	}

	log.V(1).Info("Power state already matches desired", "online", host.Spec.Online, "power_state", node.PowerState)
}

func (r *HostReconciler) syncHostStatus(ctx context.Context, host *osacopenshiftiov1alpha1.Host, node *nodes.Node) error {
	poweredOn := node.PowerState == "power on"
	host.Status.PoweredOn = &poweredOn
	return r.Status().Update(ctx, host)
}

func (r *HostReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&osacopenshiftiov1alpha1.Host{}).
		Named("host").
		Complete(r)
}
