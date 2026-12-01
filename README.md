# DRA Driver for SR-IOV Virtual Functions

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](http://www.apache.org/licenses/LICENSE-2.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/k8snetworkplumbingwg/dra-driver-sriov)](https://goreportcard.com/report/github.com/k8snetworkplumbingwg/dra-driver-sriov)
[![Coverage Status](https://coveralls.io/repos/github/k8snetworkplumbingwg/dra-driver-sriov/badge.svg)](https://coveralls.io/github/k8snetworkplumbingwg/dra-driver-sriov)

A Kubernetes Dynamic Resource Allocation (DRA) driver that enables exposure and management of SR-IOV virtual functions as cluster resources.

## Overview

This project implements a DRA driver that allows Kubernetes workloads to request and use SR-IOV virtual functions through the native Kubernetes resource allocation system. The driver integrates with the kubelet plugin system to manage SR-IOV VF lifecycle, including discovery, allocation, and cleanup.

The driver features an advanced resource filtering system that enables administrators to define fine-grained policies for how Virtual Functions are exposed and allocated based on hardware characteristics such as vendor ID, device ID, Physical Function names, PCI addresses, PCIe topology, and more.

## Features

- **Dynamic Resource Allocation**: Leverages Kubernetes DRA framework for SR-IOV VF management
- **Opt-In Device Advertisement**: Devices are only advertised when explicitly defined in a policy
- **Custom Resource Definitions**:
  - SriovResourcePolicy CRD for configuring device advertisement policies
  - DeviceAttributes CRD defines a set of arbitrary attributes that can be applied to devices selected by a SriovResourcePolicy. Policies reference DeviceAttributes objects via label selectors.
- **Controller-based Management**: Kubernetes controller pattern for resource policy lifecycle management
- **Multiple Resource Types**: Support for exposing different VF pools as distinct resource types
- **Node-targeted Policies**: Per-node resource policies with node selector support
- **CDI Integration**: Uses Container Device Interface for device injection into containers
- **NRI Integration**: Node Resource Interface support for advanced container runtime interaction
- **Kubernetes Native**: Integrates seamlessly with standard Kubernetes resource request/limit model
- **CNI Plugin Support**: Integrates with SR-IOV CNI for network configuration
- **VFIO Driver Support**: Support for both kernel and VFIO-PCI driver binding modes
- **Vhost-user Integration**: Optional mounting of vhost-user sockets for DPDK and userspace networking
- **Health Monitoring**: Built-in health check endpoints for monitoring driver status
- **Helm Deployment**: Easy deployment through Helm charts

## Requirements

- Kubernetes 1.34.0 or later (with DRA support enabled)
- SR-IOV capable network hardware  
- Container runtime with CDI support
- For `STANDALONE` mode: container runtime with NRI plugins support
- For `MULTUS` mode: Multus CNI installed and configured


## Building

To build the container image, use the following command:

```bash
CONTAINER_TOOL=podman IMAGE_NAME=localhost/dra-driver-sriov VERSION=latest make -f deployments/container/Makefile
```

You can customize the build by setting different environment variables:
- `CONTAINER_TOOL`: Container tool to use (docker, podman)
- `IMAGE_NAME`: Container image name and registry
- `VERSION`: Image tag version

### Building Binaries

To build just the binaries without containerizing:

```bash
make cmds
```

Or to build for specific platforms:

```bash
GOOS=linux GOARCH=amd64 make cmds
```

## Deployment

Deploy the DRA driver using Helm:

```bash
helm upgrade -i dra-driver-sriov --create-namespace -n dra-driver-sriov ./deployments/helm/dra-driver-sriov/
```

### Configuration Options

The Helm chart supports various configuration options through `values.yaml`:

- **Image Configuration**: Customize image repository, tag, and pull policy
- **Resource Limits**: Set resource requests and limits for driver components  
- **Node Selection**: Configure node selectors and tolerations
- **Namespace Configuration**: Configure the namespace where SriovResourcePolicy resources are watched
- **Default Interface Prefix**: Set the default interface prefix for virtual functions
- **CDI Root**: Configure the directory for CDI file generation
- **Logging**: Adjust log verbosity and format
- **Security**: Configure security contexts and service accounts
- **Health Check**: Configure health check endpoints

Example custom deployment:

```bash
helm upgrade -i dra-driver-sriov \
  --create-namespace -n dra-driver-sriov \
  --set image.tag=v0.1.0 \
  --set logging.level=5 \
  --set kubeletPlugin.defaultInterfacePrefix=net \
  ./deployments/helm/dra-driver-sriov/
```

### Configuration Modes (`STANDALONE` vs `MULTUS`)

The driver supports two networking modes controlled by `kubeletPlugin.configurationMode`.

#### `STANDALONE` mode (default)

- The driver starts its NRI plugin and handles CNI attach/detach through NRI pod sandbox events.
- During device preparation, the driver fetches `NetworkAttachmentDefinition` config and injects `deviceID` into the SR-IOV CNI config.
- If `ifName` is not provided, the driver auto-generates interface names using `kubeletPlugin.defaultInterfacePrefix` (for example `vfnet0`, `vfnet1`).
- KEP-5304 DRA device metadata via CDI-mounted files is supported in this mode, including static attributes such as PCI bus ID (attribute key `resource.kubernetes.io/pciBusID`) exposed to workloads.

References:
- Kubernetes KEP-5304 (DRA device metadata): https://github.com/kubernetes/enhancements/blob/master/keps/sig-node/5304-dra-attributes-downward-api/README.md
- Kubernetes docs - Access DRA Device Metadata: https://kubernetes.io/docs/tasks/configure-pod-container/assign-resources/access-dra-device-metadata/

Deploy in `STANDALONE` mode:

```bash
helm upgrade -i dra-driver-sriov \
  --create-namespace -n dra-sriov-driver \
  --set kubeletPlugin.configurationMode=STANDALONE \
  ./deployments/helm/dra-driver-sriov/
```

#### `MULTUS` mode

- The driver **does not start** the NRI plugin (`NRI plugin disabled due to MULTUS configuration mode`).
- The driver skips standalone-specific network preparation (no NAD config fetch and no automatic `ifName` generation).
- Multus performs network attachment and uses DRA-provided device attributes:
  - `k8s.cni.cncf.io/resourceName` must match NAD annotation `k8s.v1.cni.cncf.io/resourceName`
  - `k8s.cni.cncf.io/deviceID` is passed by Multus to the CNI plugin

- Limitation: In `MULTUS` mode, the runtime DRA device metadata update path is not active, so KEP-5304 DRA device metadata via CDI-mounted files is not supported in this mode.

Deploy in `MULTUS` mode:

```bash
helm upgrade -i dra-driver-sriov \
  --create-namespace -n dra-driver-sriov \
  --set kubeletPlugin.configurationMode=MULTUS \
  ./deployments/helm/dra-driver-sriov/
```

When running in `MULTUS` mode, create `SriovResourcePolicy` and `DeviceAttributes` in the same namespace watched by the driver (see [`demo/multus-integration-single-vf/README.md`](demo/multus-integration-single-vf/README.md)).

## Usage

Once deployed, workloads can request SR-IOV virtual functions using ResourceClaimTemplates:

```yaml
apiVersion: resource.k8s.io/v1
kind: ResourceClaimTemplate
metadata:
  name: sriov-vf
spec:
  spec:
    devices:
      requests:
      - name: vf
        exactly:
          deviceClassName: sriovnetwork.k8snetworkplumbingwg.io
```

Then reference the claim in your Pod:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: sriov-workload
spec:
  containers:
  - name: app
    image: your-app:latest
    resources:
      claims:
      - name: vf
  resourceClaims:
  - name: vf
    resourceClaimTemplateName: sriov-vf
```

### ResourceClaim status

The driver writes one entry per allocated VF to the claim's `status.devices`:

- after prepare, `data` holds the `VfConfig` that was applied;
- in `STANDALONE` mode, after the pod sandbox is up and CNI ADD has run,
  `networkData` gets the interface name and IPs from the CNI result and
  `data` becomes `{"vfConfig": ..., "cniConfig": ..., "cniResult": ...}`.

```bash
kubectl get resourceclaim <name> -o jsonpath='{.status.devices}'
```

The `STANDALONE` part is written after the sandbox has started, off the NRI
hook, so CNI ADD does not wait on the API server. A write that fails on
conflicts or transient errors goes back to the end of the queue, up to three
times; after that the driver logs `Giving up on claim network data update`.
If the API server is down long enough for the queue itself to fill up, the
update for a new pod is dropped and the driver logs
`Dropping claim status and checkpoint update`. The pod starts with its
networks attached either way. Entries of other DRA drivers on the same claim
are left alone, and the API server removes this driver's entries when the
claim is deallocated.

## Resource Filtering System

The DRA driver uses an opt-in model where administrators explicitly define which SR-IOV Virtual Functions should be advertised as Kubernetes resources. This system uses Custom Resource Definitions (CRDs) and a Kubernetes controller to manage device advertisement policies based on hardware characteristics.

**Important**: Without a matching `SriovResourcePolicy`, no devices will be advertised.

To quickly advertise **all** SR-IOV devices on **all** nodes (no filtering, no extra attributes), create a policy with a single empty config:

```yaml
apiVersion: sriovnetwork.k8snetworkplumbingwg.io/v1alpha1
kind: SriovResourcePolicy
metadata:
  name: all-devices
  namespace: dra-driver-sriov
spec:
  configs:
  - {}
```

An empty `resourceFilters` list matches every VF device, and omitting `nodeSelector` matches every node. This is useful for initial testing before defining more targeted policies. Physical functions are never matched implicitly — see [Advertising physical functions](#advertising-physical-functions-pfs) below.

### SriovResourcePolicy CRD

The `SriovResourcePolicy` custom resource defines which SR-IOV devices should be advertised as allocatable resources. Attributes are decoupled into a separate `DeviceAttributes` CRD and linked via label selectors:

```yaml
# 1. Define attributes to apply to matched devices
apiVersion: sriovnetwork.k8snetworkplumbingwg.io/v1alpha1
kind: DeviceAttributes
metadata:
  name: eth0-attrs
  namespace: dra-driver-sriov
  labels:
    pool: eth0-resource
spec:
  attributes:
    k8s.cni.cncf.io/resourceName:
      string: "eth0_resource"
---
apiVersion: sriovnetwork.k8snetworkplumbingwg.io/v1alpha1
kind: DeviceAttributes
metadata:
  name: eth1-attrs
  namespace: dra-driver-sriov
  labels:
    pool: eth1-resource
spec:
  attributes:
    k8s.cni.cncf.io/resourceName:
      string: "eth1_resource"
---
# 2. Policy selects devices and references attributes by label
apiVersion: sriovnetwork.k8snetworkplumbingwg.io/v1alpha1
kind: SriovResourcePolicy
metadata:
  name: example-policy
  namespace: dra-driver-sriov
spec:
  nodeSelector:
    nodeSelectorTerms:
    - matchExpressions:
      - key: kubernetes.io/hostname
        operator: In
        values:
        - worker-node-1
  configs:
  - deviceAttributesSelector:
      matchLabels:
        pool: eth0-resource
    resourceFilters:
    - vendors: ["8086"]           # Intel devices only
      pfNames: ["eth0"]           # Physical Function name
  - deviceAttributesSelector:
      matchLabels:
        pool: eth1-resource
    resourceFilters:
    - vendors: ["8086"]
      pfNames: ["eth1"]
      drivers: ["vfio-pci"]       # Only VFIO-bound devices
```

Each `Config` entry pairs a `deviceAttributesSelector` (label selector matching `DeviceAttributes` objects) with `resourceFilters` (device hardware criteria). Devices matching the filters are advertised, and attributes from all matching `DeviceAttributes` objects are merged onto them.

### Advertising physical functions (PFs)

By default every filter matches virtual functions only. To advertise a whole
PF for full-NIC passthrough (the common shape for InfiniBand HCAs consumed by
virtual machines), a filter must opt in with `deviceType: pf`:

```yaml
apiVersion: sriovnetwork.k8snetworkplumbingwg.io/v1alpha1
kind: SriovResourcePolicy
metadata:
  name: ib-pf-passthrough
  namespace: dra-driver-sriov
spec:
  configs:
  - deviceAttributesSelector:
      matchLabels:
        pool: ib-pf
    resourceFilters:
    - deviceType: pf
      linkType: infiniband
      pciAddresses: ["0000:19:00.0", "0000:19:00.1"]
```

Rules that keep PF advertisement safe:

- A filter without `deviceType` (and an empty `resourceFilters` list) never
  matches a PF, so host uplinks cannot be swept in accidentally. Scope PF
  filters narrowly (`pciAddresses` / `pfNames`) rather than by vendor.
- A PF with VFs configured (`sriov_numvfs > 0`) is never advertised, keeping
  a PF and its VFs mutually exclusive.
- PF entries carry `deviceType: "pf"` and `numVFs` attributes, omit `vfID`,
  and their parent fields (`pfPciAddress`, `pfDeviceID`) reference the PF
  itself. A PF bound to vfio-pci has no netdev, so `PFName`, `pfMTU` and
  `pfLinkSpeedMbps` are omitted, the link type is derived from the PCI
  subclass, and the `portGUID` of an InfiniBand PF comes from its VPD.

See [docs/design/pf-advertisement.md](docs/design/pf-advertisement.md) for the full design.

For Multus integration with `resource.k8s.io/v1` (as described in [multus-cni PR #1492](https://github.com/k8snetworkplumbingwg/multus-cni/pull/1492)), each allocated device should include:
<!-- TODO: Remove this PR reference after multus-cni PR #1492 is merged. -->

- `k8s.cni.cncf.io/resourceName`: must exactly match the NAD annotation `k8s.v1.cni.cncf.io/resourceName`
- `k8s.cni.cncf.io/deviceID`: device identifier Multus passes to the CNI plugin

Every device also carries `sriovnetwork.k8snetworkplumbingwg.io/pfMTU`, the MTU
of its PF netdev: the parent PF's on a VF, the PF's own on a PF entry. A VF
cannot carry a larger MTU than its PF, so a consumer can check a network's MTU
against it. The attribute is omitted when the PF has no netdev or its MTU
cannot be read. It is read at discovery, so a PF MTU changed later shows up
after the driver restarts.

Every device likewise carries
`sriovnetwork.k8snetworkplumbingwg.io/pfLinkSpeedMbps`, the link speed of its PF
netdev in Mb/s as the kernel reports it in `/sys/class/net/<pf>/speed` (for
example `400000` for a 400 Gb/s port). It is the line rate the PF's VFs share,
not a per-VF guarantee; an InfiniBand PF reports its active IPoIB rate. The
attribute is omitted when the PF has no netdev, its link is down at discovery,
or the speed cannot be read, and like `pfMTU` it is refreshed when the driver
restarts.

An InfiniBand device carries
`sriovnetwork.k8snetworkplumbingwg.io/portGUID` (string), the GUID a subnet
manager knows its port by, as 16 lowercase hex digits without separators (for
example `00005e03000053a7`). A fabric controller can read it from the devices
allocated to a claim to add their ports to a partition. The first source that
knows the GUID wins:

1. The kernel, for a function bound to its network/RDMA driver: GID 0 of the
   port of its RDMA device (`/sys/class/infiniband/<device>/ports/1/gids/0`),
   else the address of its IPoIB netdev.
2. For a VF, the port GUID set administratively through its PF netdev
   (`ip link set <pf> vf <n> port_guid ...`).
3. For a Mellanox/NVIDIA (`15b3`) PF, the PCI VPD, which stays readable when
   the PF is bound to vfio-pci and has neither netdev nor RDMA device: the
   adapter UUID in the `V3` keyword ends with the adapter's base MAC, and the
   port GUID is that MAC with `03:00` between its third and fourth byte.

The attribute is omitted when no source knows the GUID, and on Ethernet
devices; it is never empty or zero. A missing GUID is preferred to a wrong
one:

- A function the kernel shows more than one InfiniBand port for (an RDMA
  device with several ports, several RDMA devices, IPoIB netdevs with
  different GUIDs) has no single port GUID and takes none from another
  source. The GUIDs set through a PF netdev are used only when the PF's RDMA
  device shows exactly one port.
- The VPD rule holds for single-port adapters, so it is applied only to
  function 0 of a slot that has no other physical function, on ConnectX-4 or
  later (PCI device ID `1013` and up), which give every port its own PCI
  function. Connect-IB, ConnectX-3 and older can carry two ports on one
  function and are left out; the ports of a multi-port or multi-function
  adapter get a GUID from the kernel or none.
- A VPD is trusted only when it is whole and its checksum holds: VPD-R has to
  end with an `RV` field that brings the sum of all bytes from the start of
  the VPD through its checksum byte to 0 modulo 256.
- A VPD names the adapter, not the PCI function it is read through, so
  VPD-derived GUIDs are published for all PFs of a node or for none. When a
  PF needs one, the VPD of every Mellanox/NVIDIA InfiniBand PF the rule
  applies to is read, the ones with a kernel GUID included. The GUIDs are
  published only when each of those PFs yields one and no two share a GUID,
  serial number (`SN`) or UUID, nor one of them the kernel GUID of another
  PF, and no PF's kernel GUID differs from the one its own VPD yields.
  Otherwise the driver logs the PCI addresses that failed, collided or
  contradicted the rule and publishes no VPD-derived GUID; kernel and VF
  GUIDs are not affected.

Like the other discovery attributes the GUID is read when the driver starts
and refreshed when it restarts. A VPD that yielded a GUID is not read again
by the same driver process.

A VF of a switchdev PF also says which VLANs it can be put on. Its
representor sits on a bridge whose only way out is the uplink port, the PF or
the bond it is enslaved to (mlx5 VF-LAG), and sriov-vfio-cni only accepts a
network VLAN that uplink carries:

- `sriovnetwork.k8snetworkplumbingwg.io/uplinkVlanFiltering` (bool): the
  bridge's `vlan_filtering`. A bridge without it takes no network VLAN.
- `sriovnetwork.k8snetworkplumbingwg.io/uplinkUntaggedVlan` (int): with
  `vlan_filtering`, the VLAN the uplink carries untagged, which a network
  without a VLAN lands on. Omitted for a pure trunk, which such a network
  cannot use.
- `sriovnetwork.k8snetworkplumbingwg.io/uplinkVlans` (string): with
  `vlan_filtering`, every VLAN the uplink carries as comma-separated IDs and
  ranges, e.g. `2200-2201,3000`. Omitted when the uplink carries none or the
  list exceeds the 64 characters of a DRA attribute string.

The three are left out of PF entries, of VFs of a legacy-mode PF (the NIC tags
the VF itself and takes any VLAN), of InfiniBand VFs (handed through with no
VLAN) and of VFs whose PF is not a bridge port yet.
They are read at discovery, so uplink VLANs re-provisioned later show up after
the driver restarts.

### Filtering Criteria

The resource filtering system supports multiple filtering criteria that can be combined:

- **vendors**: Filter by PCI vendor ID (e.g., "8086" for Intel)
- **devices**: Filter by PCI device ID 
- **pciAddresses**: Filter by specific PCI addresses
- **pfNames**: Filter by Physical Function name (e.g., "eth0", "eth1")
- **pfPciAddresses**: Filter by Physical Function PCI address
- **drivers**: Filter by bound driver name (e.g., "vfio-pci", "igb_uio")
- **linkType**: Filter by NIC link type. Accepted values: "eth", "ib", "ethernet", "infiniband" (case-insensitive)

### Node Selection

Use `nodeSelector` (a `v1.NodeSelector`) to target specific nodes. Omit it to match all nodes:

```yaml
spec:
  nodeSelector:
    nodeSelectorTerms:
    - matchExpressions:
      - key: kubernetes.io/hostname
        operator: In
        values:
        - specific-node
    # Multiple terms are ORed; expressions within a term are ANDed
```

### Multiple Resource Types

Define multiple configs to create different pools of Virtual Functions, each referencing a `DeviceAttributes` object via label selector:

```yaml
spec:
  configs:
  - deviceAttributesSelector:
      matchLabels:
        pool: high-performance
    resourceFilters:
    - vendors: ["8086"]
      pfNames: ["eth0"]
  - deviceAttributesSelector:
      matchLabels:
        pool: standard-networking
    resourceFilters:
    - vendors: ["8086"]
      pfNames: ["eth1"]
```

### Using Policy-Defined Resources

Once a `SriovResourcePolicy` is applied, devices matching the policy are advertised and pods can request specific resource types using CEL expressions:

```yaml
apiVersion: resource.k8s.io/v1
kind: ResourceClaimTemplate
metadata:
  name: filtered-vf
spec:
  spec:
    devices:
      requests:
      - name: vf
        exactly:
          deviceClassName: sriovnetwork.k8snetworkplumbingwg.io
          selectors:
          - cel:
              expression: device.attributes["k8s.cni.cncf.io"].resourceName == "eth0_resource"
```

## VfConfig Parameters

The `VfConfig` resource defines how Virtual Functions are configured and exposed to containers. All VfConfig parameters are optional with sensible defaults:

### Core Parameters

- **`driver`**: Driver binding mode for the Virtual Function
  - `""` (default): Use kernel networking driver
  - `"vfio-pci"`: Bind to VFIO-PCI driver for userspace access (DPDK, etc.)

- **`ifName`**: Network interface name inside the container
  - Default: Auto-generated (typically `net1`, `net2`, etc.)
  - Only relevant for kernel driver mode

- **`netAttachDefName`**: Reference to NetworkAttachmentDefinition resource
  - Defines CNI configuration for the interface
  - Required for network connectivity

- **`netAttachDefNamespace`**: Namespace of the NetworkAttachmentDefinition
  - Default: Same namespace as the pod
  - Optional parameter for cross-namespace references

- **`mac`**: MAC address to assign to the Virtual Function
  - Default: `""` (no MAC override)
  - Passed to the CNI plugin as the standard `mac` capability argument, so it
    takes effect only when the referenced NetworkAttachmentDefinition declares
    `"capabilities": {"mac": true}` in its CNI config
  - A MAC is per-workload: set it in the config of a dedicated ResourceClaim,
    not in a ResourceClaimTemplate shared by many consumers

### Advanced Parameters

- **`addVhostMount`**: Mount vhost-user sockets into the container
  - `false` (default): No vhost-user socket mounting
  - `true`: Mount vhost-user sockets for accelerated userspace networking
  - Typically used with DPDK applications requiring vhost-user interfaces
  - Creates socket paths accessible by userspace networking frameworks

### Usage Examples

**Basic Kernel Networking:**
```yaml
parameters:
  apiVersion: sriovnetwork.k8snetworkplumbingwg.io/v1alpha1
  kind: VfConfig
  ifName: net1
  netAttachDefName: sriov-network
```

**VFIO for DPDK Applications:**
```yaml
parameters:
  apiVersion: sriovnetwork.k8snetworkplumbingwg.io/v1alpha1
  kind: VfConfig
  driver: vfio-pci
  addVhostMount: true
  netAttachDefName: sriov-management
```

### Example Workloads

The `demo/` directory contains comprehensive example scenarios demonstrating different usage patterns:

#### Single VF Claim (`demo/single-vf-claim/`)
Complete example showing a pod requesting a single SR-IOV virtual function:
- Basic SR-IOV Virtual Function allocation using DRA
- Standard kernel-mode networking with SR-IOV acceleration  
- Simple container deployment with high-performance networking
- VfConfig parameters for kernel networking:
  - `ifName: net1`: Network interface name in the container
  - `netAttachDefName: vf-test1`: References the NetworkAttachmentDefinition
  - `driver`: Driver binding mode (default: kernel driver)
  - `addVhostMount`: Mount vhost-user sockets (default: false)

#### Multiple VF Claim (`demo/multiple-vf-claim/`)
Demonstrates requesting multiple Virtual Functions in a single resource claim:
- Allocates multiple VFs (configurable count) for high-availability scenarios
- Load balancing and bandwidth aggregation use cases
- Multi-interface networking setup
- VfConfig applies to all allocated VFs in the claim
- Automatic interface naming (typically net1, net2, etc.)

#### Resource Policies (`demo/resource-policies/`)  
Shows how to use SriovResourcePolicy for controlling device advertisement:
- Advertise VFs based on vendor ID, Physical Function names, and hardware attributes
- Multiple resource configurations for different network interfaces
- Node-targeted policies with selector support

#### VFIO Driver Configuration (`demo/vfio-driver/`)
Illustrates VFIO-PCI driver configuration for userspace applications:
- Configure Virtual Functions with VFIO-PCI driver for DPDK applications
- Device passthrough for high-performance userspace networking
- Vhost-user socket mounting for container networking acceleration
- VfConfig parameters for userspace networking:
  - `driver: vfio-pci`: Binds VF to VFIO-PCI driver instead of kernel driver
  - `addVhostMount: true`: Mounts vhost-user sockets into the container
  - `ifName`: Interface name (optional for VFIO mode)
  - `netAttachDefName`: Network attachment definition for management interface

#### Multus Integration: Single VF (`demo/multus-integration-single-vf/`)
Shows end-to-end Multus + DRA attachment for one VF:
- Uses `DeviceAttributes` and `SriovResourcePolicy` to publish `k8s.cni.cncf.io/resourceName`
- Demonstrates exact match between device `resourceName` and NAD annotation
- Uses one `ResourceClaimTemplate` and one Multus secondary interface

#### Multus Integration: Multiple VFs (`demo/multus-integration-multiple-vf/`)
Demonstrates consuming two VFs from one claim:
- Requests `count: 2` from one `ResourceClaimTemplate`
- Uses repeated network annotation (`vf-test1,vf-test1`) for two interfaces
- Relies on Multus-required device attributes (`resourceName`, `deviceID`)

#### Multus Integration: Multiple Resource Claims (`demo/multus-integration-multiple-resourceclaim/`)
Demonstrates independent claims mapped to different Multus networks:
- Two NADs with different `resourceName` values
- Two separate claim references in one pod (`sriov1`, `sriov2`)
- Useful for isolated control/data-plane style topologies

## Project Structure

```
├── cmd/
│   └── dra-driver-sriov/          # Main driver executable
├── pkg/
│   ├── driver/                    # Core driver implementation
│   ├── controller/                # Kubernetes controller for resource policies
│   ├── devicestate/               # Device state management and discovery
│   ├── api/                       # API definitions
│   │   ├── sriovdra/v1alpha1/     # SriovResourcePolicy and DeviceAttributes CRD definitions
│   │   └── virtualfunction/v1alpha1/ # Virtual Function API types
│   ├── cdi/                       # CDI integration
│   ├── cni/                       # CNI plugin integration
│   ├── nri/                       # NRI (Node Resource Interface) integration
│   ├── podmanager/                # Pod lifecycle management
│   ├── host/                      # Host system interaction
│   ├── types/                     # Type definitions and configuration
│   ├── consts/                    # Constants and driver configuration
│   └── flags/                     # Command-line flag handling
├── deployments/
│   ├── container/                 # Container build configuration
│   └── helm/                      # Helm chart
├── demo/                          # Example workload configurations
│   ├── single-vf-claim/           # Single VF allocation example
│   ├── multiple-vf-claim/         # Multiple VF allocation example
│   ├── claim-for-deployment/      # Deployment with claim template example
│   ├── resource-policies/         # Resource policy configuration example
│   ├── resourceclaim/             # Direct ResourceClaim examples
│   ├── resource-alignment/        # Resource alignment and placement examples
│   ├── extended-resource/         # Extended resource based examples
│   ├── vfio-driver/               # VFIO-PCI driver configuration example
│   ├── multus-integration-single-vf/ # Multus single VF integration
│   ├── multus-integration-multiple-vf/ # Multus multiple VF integration
│   └── multus-integration-multiple-resourceclaim/ # Multus multiple claims integration
├── hack/                          # Build and development scripts
├── test/                          # Test suites
└── vendor/                        # Go module dependencies
```

### Key Components

- **Driver**: Main gRPC service implementing DRA kubelet plugin interface
- **Resource Policy Controller**: Kubernetes controller managing SriovResourcePolicy lifecycle and device advertisement
- **Device State Manager**: Tracks available and allocated SR-IOV virtual functions
- **SriovResourcePolicy CRD**: Custom resource for defining device advertisement policies (opt-in model)
- **DeviceAttributes CRD**: Custom resource for defining arbitrary attributes applied to policy-matched devices via label selectors
- **CDI Generator**: Creates Container Device Interface specifications for VFs
- **NRI Plugin**: Node Resource Interface integration for container runtime interaction
- **Pod Manager**: Manages pod lifecycle and resource allocation
- **CNI Runtime**: Integrates with CNI plugins for network configuration
- **Host Interface**: System-level operations for device discovery and driver binding
- **Health Check**: Monitors driver health and readiness

## Development

### Prerequisites

- Go 1.27.0
- Make
- Container tool (Docker/Podman)
- Kubernetes cluster with DRA enabled

### Building from Source

```bash
# Clone the repository
git clone https://github.com/k8snetworkplumbingwg/dra-driver-sriov.git
cd dra-driver-sriov

# Build binaries
make build

# Run tests
make test

# Build container image
make -f deployments/container/Makefile
```

### Testing

The project includes unit tests and end-to-end tests:

```bash
# Run unit tests
make test

# Run unit tests with the race detector, as CI does
make test-coverage

# Run with coverage
make coverage

# Run linting and format checks
make check
```

## Contributing

We welcome contributions to the DRA Driver for SR-IOV Virtual Functions project!

### How to Contribute

1. **Fork the repository** on GitHub
2. **Create a feature branch** from `main`
3. **Make your changes** following the coding standards
4. **Add tests** for new functionality
5. **Ensure all tests pass** with `make test check`
6. **Submit a pull request** with a clear description

### Development Guidelines

- Follow Go conventions and use `gofmt` for formatting
- Write unit tests for new code
- Update documentation for user-facing changes
- Use semantic commit messages
- Ensure backward compatibility when possible

### Code Style

- Run `make fmt` to format code
- Run `make check` to verify linting and style
- Follow Kubernetes coding conventions
- Add appropriate logging with structured fields

### Reporting Issues

Please use GitHub Issues to report bugs or request features:

- Use clear, descriptive titles
- Provide detailed reproduction steps for bugs
- Include relevant logs and configuration
- Specify Kubernetes and driver versions

### License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

This project builds upon:
- [Kubernetes Dynamic Resource Allocation](https://kubernetes.io/docs/concepts/scheduling-eviction/dynamic-resource-allocation/)
- [Container Device Interface](https://github.com/cncf-tags/container-device-interface)
- [SR-IOV CNI](https://github.com/k8snetworkplumbingwg/sriov-cni)
