/*
 * Copyright 2025 The Kubernetes Authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package consts

import (
	"time"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/dynamic-resource-allocation/deviceattribute"
)

const (
	GroupName                  = "sriovnetwork.k8snetworkplumbingwg.io"
	DriverName                 = "sriovnetwork.k8snetworkplumbingwg.io"
	DriverPluginCheckpointFile = "checkpoint.json"
	MultusAttributePrefix      = "k8s.cni.cncf.io"

	AttributePciAddress         = DriverName + "/pciAddress"
	AttributePFName             = DriverName + "/PFName"
	AttributeEswitchMode        = DriverName + "/EswitchMode"
	AttributeVendorID           = DriverName + "/vendor"
	AttributeDeviceID           = DriverName + "/deviceID"
	AttributePFDeviceID         = DriverName + "/pfDeviceID"
	AttributeVFID               = DriverName + "/vfID"
	AttributeResourceName       = DriverName + "/resourceName"
	AttributeLinkType           = DriverName + "/linkType"
	AttributeRDMACapable        = DriverName + "/rdmaCapable"
	AttributeInterfaceName      = DriverName + "/interfaceName"
	AttributeMultusDeviceID     = MultusAttributePrefix + "/deviceID"
	AttributeMultusResourceName = MultusAttributePrefix + "/resourceName"
	// Use upstream Kubernetes standard attribute prefix for pciAddress
	AttributeStandardPciAddress = deviceattribute.StandardDeviceAttributePrefix + "pciBusID"
	// AttributePfPciAddress is for the PCI address of the Physical Function (PF).
	AttributePfPciAddress = DriverName + "/pfPciAddress"
	// AttributeDeviceType marks the function type of the device: "vf" or "pf".
	// Stamped on every discovered device so filters and CEL selectors can
	// rely on its presence.
	AttributeDeviceType = DriverName + "/deviceType"
	// AttributeNumVFs is the number of VFs currently configured on a PF
	// device. Only present on "pf" entries; used to keep a PF and its VFs
	// mutually exclusive at advertisement time.
	AttributeNumVFs = DriverName + "/numVFs"
	// AttributePfMTU is the MTU of the device's PF netdev: the parent PF's
	// on a VF, the PF's own on a "pf" entry. A VF cannot carry a larger MTU
	// than its PF, so consumers can check a network's MTU against it.
	// Omitted when the PF has no netdev (e.g. bound to vfio-pci) or its MTU
	// cannot be read. Discovery runs at driver start, so a PF MTU changed
	// later shows up after a restart.
	AttributePfMTU = DriverName + "/pfMTU"
	// AttributePfLinkSpeedMbps is the link speed of the device's PF netdev
	// in Mb/s, as the kernel reports it in /sys/class/net/<pf>/speed: the
	// parent PF's on a VF, the PF's own on a "pf" entry. It is the line rate
	// the PF's VFs share, not a per-VF guarantee. An InfiniBand PF reports
	// its active IPoIB rate (e.g. 400000 for 4X NDR). Omitted when the PF
	// has no netdev, its link is down, or the speed cannot be read.
	// Discovery runs at driver start, so a renegotiated speed shows up after
	// a restart.
	AttributePfLinkSpeedMbps = DriverName + "/pfLinkSpeedMbps"
	// AttributeUplinkVlanFiltering, AttributeUplinkUntaggedVlan and
	// AttributeUplinkVlans say which VLANs a VF of a switchdev PF can be put
	// on: what the uplink of its representor's bridge carries (the PF, or
	// the bond it is enslaved to), which sriov-vfio-cni checks a network's
	// VLAN against. uplinkVlanFiltering is the bridge's vlan_filtering; a
	// bridge without it takes no VLAN. With it, uplinkUntaggedVlan is the
	// VLAN the uplink carries untagged, which a network without a VLAN
	// lands on (omitted when the uplink is a pure trunk), and uplinkVlans
	// every VLAN the uplink carries, as comma-separated IDs and ranges
	// ("2200-2201,3000"; omitted when it carries none or the list exceeds
	// a DRA attribute string). VF entries only, and none at all in legacy
	// mode, where the VF is tagged in the NIC and any VLAN goes, on
	// InfiniBand, which takes no VLAN, or when the uplink cannot be read.
	// Discovery runs at driver start, so re-provisioned uplink VLANs show
	// up after a restart.
	AttributeUplinkVlanFiltering = DriverName + "/uplinkVlanFiltering"
	AttributeUplinkUntaggedVlan  = DriverName + "/uplinkUntaggedVlan"
	AttributeUplinkVlans         = DriverName + "/uplinkVlans"
	// AttributePortGUID is the InfiniBand port GUID of the device, the
	// identity a subnet manager knows its port by: 16 lowercase hex digits
	// without separators ("00005e03000053a7"). InfiniBand devices only, and
	// omitted when the GUID is unknown. The first source that knows it wins:
	// the kernel, for a function bound to its network/RDMA driver (GID 0 of
	// the RDMA device's port, else the IPoIB netdev address); for a VF, the
	// port GUID set administratively through the netdev of a single-port
	// PF; for a Mellanox/NVIDIA PF without a kernel driver (bound to
	// vfio-pci), the adapter's base MAC from its PCI VPD with 03:00 in the
	// middle. A function the kernel shows more than one port for takes no
	// GUID from any source. The VPD rule holds for single-port adapters, so
	// it is applied only to function 0 of a slot that has no other physical
	// function, on ConnectX-4 or later (one PCI function per port), to a VPD
	// whose checksum holds, and for all PFs of a node or none: only when
	// every PF the rule applies to yields a GUID, no two share a GUID,
	// serial number or UUID, and none has a kernel GUID that differs from
	// its VPD's. Discovery runs at driver start, so a GUID
	// assigned later shows up after a restart.
	AttributePortGUID = DriverName + "/portGUID"

	// DeviceTypeVF and DeviceTypePF are the values of AttributeDeviceType.
	DeviceTypeVF = "vf"
	DeviceTypePF = "pf"

	// this is the most-common nonstandard prefix, supported by dranet and dracpu
	DraNetCompatPrefix = "dra.net"
	AttributeNUMANode  = DraNetCompatPrefix + "/numaNode"

	// Network device constants
	NetClass  = 0x02 // Network controller class
	SysBusPci = "/sys/bus/pci/devices"

	// Eswitch mode constants (as reported by devlink)
	EswitchModeLegacy    = "legacy"
	EswitchModeSwitchdev = "switchdev"

	// Link type constants
	LinkTypeEth        = "eth"
	LinkTypeEthernet   = "ethernet"
	LinkTypeIB         = "ib"
	LinkTypeInfiniband = "infiniband"
	LinkTypeUnknown    = "unknown"

	// RDMA device constants
	SysClassInfiniband = "/sys/class/infiniband"

	// VendorIDMellanox is the PCI vendor ID of Mellanox/NVIDIA adapters.
	VendorIDMellanox = "15b3"
)

// Kubernetes standard attributes
var (
	// AttributePCIeRoot identifies the PCIe root complex of the device
	AttributePCIeRoot resourceapi.QualifiedName = deviceattribute.StandardDeviceAttributePCIeRoot
	// AttributeStandardNUMANode is the device's NUMA node under the name other
	// DRA drivers (dra-driver-cpu, dra-driver-xpu) publish too, so that a
	// claim can match a VF's NUMA node to theirs. Unlike AttributeNUMANode it
	// is omitted when the kernel reports no NUMA affinity (-1).
	AttributeStandardNUMANode resourceapi.QualifiedName = deviceattribute.StandardDeviceAttributeNUMANode
)

// ReservedAttributes is the set of attribute keys populated by driver discovery
// (DiscoverSriovDevices). Policy-defined DeviceAttributes must NOT override these
// keys — any attempt will be silently skipped with a warning log.
var ReservedAttributes = map[resourceapi.QualifiedName]bool{
	AttributeVendorID:            true,
	AttributeDeviceID:            true,
	AttributePFDeviceID:          true,
	AttributePciAddress:          true,
	AttributeMultusDeviceID:      true,
	AttributePFName:              true,
	AttributeEswitchMode:         true,
	AttributeVFID:                true,
	AttributePCIeRoot:            true,
	AttributePfPciAddress:        true,
	AttributeStandardPciAddress:  true,
	AttributeLinkType:            true,
	AttributeRDMACapable:         true,
	AttributeNUMANode:            true,
	AttributeStandardNUMANode:    true,
	AttributeDeviceType:          true,
	AttributeNumVFs:              true,
	AttributePfMTU:               true,
	AttributePfLinkSpeedMbps:     true,
	AttributeUplinkVlanFiltering: true,
	AttributeUplinkUntaggedVlan:  true,
	AttributeUplinkVlans:         true,
	AttributePortGUID:            true,
}

type ConfigurationMode string

const (
	ConfigurationModeStandalone ConfigurationMode = "STANDALONE"
	ConfigurationModeMultus     ConfigurationMode = "MULTUS"
)

// DefaultPrepareStatusTimeout bounds the claim status writes of one prepare call.
const DefaultPrepareStatusTimeout = 10 * time.Second

var Backoff = wait.Backoff{
	Duration: 100 * time.Millisecond, // Initial delay
	Factor:   2.0,                    // Exponential factor
	Jitter:   0.1,                    // 10% jitter
	Steps:    5,                      // Maximum 5 attempts
	Cap:      2 * time.Second,        // Maximum delay between attempts
}
