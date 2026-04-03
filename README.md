# host-management-openstack

Kubernetes controller that manages bare metal nodes via OpenStack Ironic. Watches Host CRs (defined in [osac-operator](https://github.com/DanNiESh/osac-operator)) and reconciles the desired state to Ironic.

## Description

This controller filters Host CRs where `spec.hostManagementClass == "openstack"` and uses `spec.id` as the Ironic node UUID to manage node lifecycle through Ironic.

## Test locally (with Ironic)

Run the host controller on your machine and point it at your Ironic API. You need a Kubernetes API (e.g. a `kind` cluster) so the controller can watch Host CRs; the controller runs locally and talks to Ironic from your local machine.

### 1. Create a kind cluster

```bash
kind create cluster --name host-mgmt-test
```

### 2. Install the Host CRD from osac-operator

The Host CR is defined in the [osac-operator](https://github.com/DanNiESh/osac-operator) `host-operator` branch.

```bash
kubectl apply -f <path-to-osac-operator>/config/crd/bases/osac.openshift.io_hosts.yaml
```

### 3. Set Ironic URL and token

```bash
export IRONIC_URL="https://ironic-url"
export OSAC_AUTH_TOKEN="token"  # e.g. openstack token issue -f value -c id
export IRONIC_INSECURE=true     # optional, if using self-signed certs
```

### 4. Run the controller

```bash
make run
```

The controller will use `IRONIC_URL` and `OSAC_AUTH_TOKEN` to connect to Ironic.

### 5. Apply a sample Host CR

In another terminal:

```bash
kubectl apply -f config/samples/v1alpha1_host.yaml
```

### 6. Verify

```bash
# Check Host status
kubectl get host host-sample -n osac-namespace -o yaml

# Watch controller logs for reconciliation
```

## Getting Started

### Prerequisites
- go version v1.25.0+
- docker version 17.03+
- kubectl version v1.11.3+
- Access to a Kubernetes v1.11.3+ cluster
- Access to an OpenStack Ironic endpoint

### To Deploy on the cluster
**Build and push your image to the location specified by `IMG`:**

```sh
make docker-build docker-push IMG=<some-registry>/host-management-openstack:tag
```

**Install the Host CRD (from osac-operator):**

```sh
kubectl apply -f <path-to-osac-operator>/config/crd/bases/osac.openshift.io_hosts.yaml
```

**Deploy the Manager to the cluster with the image specified by `IMG`:**

```sh
make deploy IMG=<some-registry>/host-management-openstack:tag
```

> **NOTE**: If you encounter RBAC errors, you may need to grant yourself cluster-admin
privileges or be logged in as admin.

**Create instances of your solution**
You can apply the samples (examples) from the config/sample:

```sh
kubectl apply -k config/samples/
```

### To Uninstall
**Delete the instances (CRs) from the cluster:**

```sh
kubectl delete -k config/samples/
```

**UnDeploy the controller from the cluster:**

```sh
make undeploy
```

## Contributing

**NOTE:** Run `make help` for more information on all potential `make` targets

More information can be found via the [Kubebuilder Documentation](https://book.kubebuilder.io/introduction.html)

## License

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
