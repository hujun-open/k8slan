/*
Copyright 2025.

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

package v1beta1

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"path/filepath"
	"strings"

	ncv1 "github.com/k8snetworkplumbingwg/network-attachment-definition-client/pkg/apis/k8s.cni.cncf.io/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

const (
	DefaultVxPort = 4789
	DefaultVxGrp  = "FF02:0:0:0:0:0:0:14"
)

// LocalOnlyMTU is the MTU used for LANs with localOnly set, as there is no VxLAN encapsulation overhead.
const LocalOnlyMTU = 9978

// LANSpec defines the desired state of LAN
// +kubebuilder:validation:XValidation:rule="(has(self.localOnly) && self.localOnly) || (has(self.vxlan) && has(self.vni) && has(self.vxlanGrp))",message="vxlan, vni and vxlanGrp are required unless localOnly is true"
type LANSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	//linux namespace name where LAN bridge, vxlan interfaces live in
	// +required
	NS *string `json:"ns,omitempty"`
	//LAN bridge interface name
	// +required
	BridgeName *string `json:"bridge,omitempty"`
	//LAN VxLAN interface name, required unless localOnly is true
	// +optional
	VxLANName *string `json:"vxlan,omitempty"`
	//VxLAN VNI, required unless localOnly is true
	// +optional
	VNI *int32 `json:"vni,omitempty"`
	//VxLAN multicast group address, required unless localOnly is true
	// +optional
	VxLANGrp *string `json:"vxlanGrp,omitempty"`
	//default VxLAN device name if not spcified in vxlanDevMap
	// +optional
	DefaultVxDev string `json:"defaultVxlanDev,omitempty"`
	//a map between k8s worker name and its interface name used as the LAN VxLAN interface's device
	// +optional
	VxDevMap map[string]string `json:"vxlanDevMap,omitempty"`
	//VxLAN UDP port
	// +optional
	VxPort *int32 `json:"vxlanPort,omitempty"`
	//A list of spoke name
	// +required
	SpokeList []string `json:"spokes,omitempty"`
	//if true, no VxLAN interface is created or attached, all attachments of this LAN must be on the same worker;
	//the LAN MTU is 9978 in this case.
	// +kubebuilder:default=false
	// +optional
	LocalOnly bool `json:"localOnly,omitempty"`
}

const (
	maxLinuxIfNameLen = 13
	FinalizerPrefix   = "finalizer.k8slan.io"
)

func checkInterfaceName(ifname string) error {
	nlen := len(ifname)
	if nlen == 0 || nlen > maxLinuxIfNameLen {
		return fmt.Errorf("invalid length of interface name %v, must be 1..%d", ifname, maxLinuxIfNameLen)
	}
	return nil
}

func (spec *LANSpec) Validate() error {

	if err := checkInterfaceName(*spec.BridgeName); err != nil {
		return err
	}

	if strings.TrimSpace(*spec.NS) == "" {
		return fmt.Errorf("ns is not specified")
	}
	if !spec.LocalOnly {
		if spec.VxLANName == nil || spec.VNI == nil || spec.VxLANGrp == nil {
			return fmt.Errorf("vxlan, vni and vxlanGrp are required unless localOnly is true")
		}
		if err := checkInterfaceName(*spec.VxLANName); err != nil {
			return err
		}
		if *spec.VNI <= 0 || *spec.VNI > 0xFFFFFF {
			return fmt.Errorf("invalid vni %d, must be 1..16777215", *spec.VNI)
		}
		addr, err := netip.ParseAddr(*spec.VxLANGrp)
		if err != nil {
			return fmt.Errorf("%v is not valid address. %w", *spec.VxLANGrp, err)
		}
		if !addr.IsMulticast() {
			return fmt.Errorf("%v is not a multicast address", *spec.VxLANGrp)
		}
	}
	if len(spec.SpokeList) == 0 || len(spec.SpokeList) > 4095 {
		return fmt.Errorf("the number of vlan names must be in range of 1..4095")
	}
	for _, ifname := range spec.SpokeList {
		if err := checkInterfaceName(ifname); err != nil {
			return err
		}
	}
	return nil
}

// LANStatus defines the observed state of LAN.
type LANStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the LAN resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// LAN is the Schema for the lans API
type LAN struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of LAN
	// +required
	Spec LANSpec `json:"spec"`

	// status defines the observed state of LAN
	// +optional
	Status LANStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// LANList contains a list of LAN
type LANList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []LAN `json:"items"`
}

func init() {
	SchemeBuilder.Register(&LAN{}, &LANList{})
}

const (
	ResourceNamespace = "macvtap.k8slan.io"
	MACVTAPPreffix    = "k8slan-mac-"
	VETHPreffix       = "k8slan-veth-"
)

func IsMACVTAPResource(resName string) bool {
	return strings.HasPrefix(resName, MACVTAPPreffix)
}

func GetDPResouceName(lan, spoke string, isDummyMac bool) string {
	if isDummyMac {
		return VETHPreffix + lan + "-" + spoke
	}
	return MACVTAPPreffix + lan + "-" + spoke
}

func GetSpokeNameFromResourceName(resName, lan string) string {
	switch {
	case strings.HasPrefix(resName, VETHPreffix):
		return strings.TrimPrefix(resName, VETHPreffix+lan+"-")
	case strings.HasPrefix(resName, MACVTAPPreffix):
		return strings.TrimPrefix(resName, MACVTAPPreffix+lan+"-")

	}
	return "badname"
}

func GetMACVTAPInterfaceName(resName, lan string) string {
	spoke := GetSpokeNameFromResourceName(resName, lan)
	if IsMACVTAPResource(resName) {
		return spoke + "M"
	}
	return spoke + "V"

}

func GetDefNADName(lan, spoke string, isVeth bool) string {
	return GetDPResouceName(lan, spoke, isVeth)
}
func GetAddrNADName(lan, spoke string) string {
	return GetDefNADName(lan, spoke, true) + "-withaddr"
}

const (
	realK8sLANNetNSFolder = "/run/k8slan/netns"
)

// +kubebuilder:object:generate=false
// +kubebuilder:object:root=false
type Route struct {
	To  netip.Prefix `json:"to"`
	Via netip.Addr   `json:"via"`
}

func GenNAD(lanName, spokeName, ns string, isVeth bool, addrs []netip.Prefix, routes []Route) *ncv1.NetworkAttachmentDefinition {
	// macvtapTemplate := `{
	//   "cniVersion": "0.3.1",
	//   "name": "%v",
	//   "type": "macvtap"
	// }`
	// vethTempalte := `{
	//   "cniVersion": "0.3.1",
	//   "name": "%v",
	//   "type": "k8slanveth",
	//   "addrs": %v,
	//   "routes": %v,
	//   "disableTxChecksum": true,
	//   "veth": "%v",
	//   "peerNS": "%v"
	// }`
	vethCNICfg := DefK8sLANVethPluginConf()

	resName := GetDPResouceName(lanName, spokeName, isVeth)
	// cfgStr := fmt.Sprintf(macvtapTemplate, resName)
	// addrStr := ""
	// routeStr := ""
	nadName := GetDefNADName(lanName, spokeName, isVeth)
	if addrs != nil && isVeth {
		nadName = GetAddrNADName(lanName, spokeName)
	}
	macCNICfg := GetMACVTAPPluginConf(nadName)
	cfgStr := ""
	if !IsMACVTAPResource(resName) {
		// cfgStr = fmt.Sprintf(vethTempalte, nadName, addrStr, routeStr, GetSpokeNameFromResourceName(resName, lanName), filepath.Join(realK8sLANNetNSFolder, lanName))
		vethCNICfg.Name = nadName
		vethCNICfg.VethName = GetSpokeNameFromResourceName(resName, lanName)
		vethCNICfg.PeerNS = filepath.Join(realK8sLANNetNSFolder, lanName)
		// if len(addrs) > 0 && isVeth {
		// addrBuf, _ := json.Marshal(addrs)
		// addrStr = string(addrBuf)
		// rBuf, _ := json.Marshal(routes)
		// routeStr = string(rBuf)
		vethCNICfg.Addresses = addrs
		vethCNICfg.Routes = routes
		// cfgStr = fmt.Sprintf(vethTempalte, nadName, addrStr, routeStr, GetSpokeNameFromResourceName(resName, lanName), filepath.Join(realK8sLANNetNSFolder, lanName))
		// }
		buf, err := json.Marshal(*vethCNICfg)
		if err != nil {
			panic(err)
		}
		cfgStr = string(buf)
	} else {
		buf, err := json.Marshal(*macCNICfg)
		if err != nil {
			panic(err)
		}
		cfgStr = string(buf)
	}

	nad := &ncv1.NetworkAttachmentDefinition{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "k8s.cni.cncf.io/v1",
			Kind:       "NetworkAttachmentDefinition",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      nadName,
			Namespace: ns,
			Annotations: map[string]string{
				"k8s.v1.cni.cncf.io/resourceName": fmt.Sprintf("%v/%v", ResourceNamespace, resName)},
		},
		Spec: ncv1.NetworkAttachmentDefinitionSpec{
			Config: cfgStr,
		},
	}
	return nad
}

func (lanspec *LANSpec) GetNADs(lanName, ns string) []*ncv1.NetworkAttachmentDefinition {
	// macvtapTemplate := `{
	//   "cniVersion": "0.3.1",
	//   "name": "%v",
	//   "type": "macvtap"
	// }`
	// vethTempalte := `{
	//   "cniVersion": "0.3.1",
	//   "name": "%v",
	//   "type": "k8slanveth",
	//   "disableTxChecksum": true,
	//   "veth": "%v",
	//   "peerNS": "%v"
	// }`
	// genNAD := func(resName, ns string) *ncv1.NetworkAttachmentDefinition {
	// 	cfgStr := fmt.Sprintf(macvtapTemplate, resName)
	// 	if !IsMACVTAPResource(resName) {
	// 		cfgStr = fmt.Sprintf(vethTempalte, resName, GetSpokeNameFromResourceName(resName, lanName), filepath.Join(realK8sLANNetNSFolder, lanName))
	// 	}
	// 	return &ncv1.NetworkAttachmentDefinition{
	// 		TypeMeta: metav1.TypeMeta{
	// 			APIVersion: "k8s.cni.cncf.io/v1",
	// 			Kind:       "NetworkAttachmentDefinition",
	// 		},
	// 		ObjectMeta: metav1.ObjectMeta{
	// 			Name:      resName,
	// 			Namespace: ns,
	// 			Annotations: map[string]string{
	// 				"k8s.v1.cni.cncf.io/resourceName": fmt.Sprintf("%v/%v", ResourceNamespace, resName)},
	// 		},
	// 		Spec: ncv1.NetworkAttachmentDefinitionSpec{
	// 			Config: cfgStr,
	// 		},
	// 	}
	// }
	r := []*ncv1.NetworkAttachmentDefinition{}
	for _, spoke := range lanspec.SpokeList {
		r = append(r, GenNAD(lanName, spoke, ns, true, nil, nil))
		r = append(r, GenNAD(lanName, spoke, ns, false, nil, nil))
	}
	return r
}

type AddRequest struct {
	NewLan          *LAN
	ExistingNSNames []string
}
