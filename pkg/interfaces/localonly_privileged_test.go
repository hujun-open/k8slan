//go:build privileged

package interfaces

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/containernetworking/plugins/pkg/ns"
	"github.com/hujun-open/k8slan/api/v1beta1"
	"github.com/vishvananda/netlink"
)

func strPtr(s string) *string { return &s }

func i32Ptr(v int32) *int32 { return &v }

func addUnderlay(t *testing.T, name string) {
	t.Helper()
	la := netlink.NewLinkAttrs()
	la.Name = name
	la.MTU = 1500
	if err := netlink.LinkAdd(&netlink.Dummy{LinkAttrs: la}); err != nil {
		t.Fatalf("add underlay: %v", err)
	}
	link, err := netlink.LinkByName(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := netlink.LinkSetUp(link); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = LinkDelete(name) })
}

func lanSpec(netNS, underlay string, vni int32) *v1beta1.LANSpec {
	return &v1beta1.LANSpec{
		NS:           strPtr(netNS),
		BridgeName:   strPtr("br" + netNS),
		VxLANName:    strPtr("vx" + netNS),
		VNI:          i32Ptr(vni),
		VxLANGrp:     strPtr("ff02::14"),
		VxPort:       i32Ptr(4789),
		DefaultVxDev: underlay,
		SpokeList:    []string{"sp0"},
	}
}

func withNS(t *testing.T, netNS string, fn func() error) {
	t.Helper()
	lanNS, err := ns.GetNS(filepath.Join("/var/run/netns", netNS))
	if err != nil {
		t.Fatal(err)
	}
	defer lanNS.Close()
	if err := lanNS.Do(func(ns.NetNS) error { return fn() }); err != nil {
		t.Fatal(err)
	}
}

func TestEnsureLocalOnly(t *testing.T) {
	const netNS = "lanslocal"
	addUnderlay(t, "under5")
	t.Cleanup(func() {
		_ = DeleteNamed(netNS)
		for _, n := range []string{"lo0", "lo0M0", "lo1", "lo1M0"} {
			_ = LinkDelete(n)
		}
	})
	spec := lanSpec(netNS, "under5", 70)
	if _, err := Ensure("lo0M0", "lo0", spec, "host", "passthru", false); err != nil {
		t.Fatal(err)
	}
	local := lanSpec(netNS, "", 70)
	local.LocalOnly = true
	local.VxLANName, local.VNI, local.VxLANGrp, local.VxPort = nil, nil, nil, nil
	for _, sp := range []string{"lo0", "lo1"} {
		if _, err := Ensure(sp+"M0", sp, local, "host", "passthru", false); err != nil {
			t.Fatal(err)
		}
	}
	withNS(t, netNS, func() error {
		br, err := netlink.LinkByName("br" + netNS)
		if err != nil {
			return err
		}
		if br.Attrs().MTU != v1beta1.LocalOnlyMTU {
			return fmt.Errorf("bridge mtu %d", br.Attrs().MTU)
		}
		links, err := netlink.LinkList()
		if err != nil {
			return err
		}
		for _, l := range links {
			if l.Type() == "vxlan" {
				return fmt.Errorf("unexpected vxlan interface %s", l.Attrs().Name)
			}
		}
		for _, p := range []string{"lo0p", "lo1p"} {
			peer, err := netlink.LinkByName(p)
			if err != nil {
				return err
			}
			if peer.Attrs().MasterIndex != br.Attrs().Index || peer.Attrs().MTU != v1beta1.LocalOnlyMTU {
				return fmt.Errorf("peer %s master %d mtu %d", p, peer.Attrs().MasterIndex, peer.Attrs().MTU)
			}
		}
		return nil
	})
	for _, sp := range []string{"lo0", "lo1"} {
		l, err := netlink.LinkByName(sp)
		if err != nil {
			t.Fatal(err)
		}
		if l.Attrs().MTU != v1beta1.LocalOnlyMTU {
			t.Fatalf("spoke %s mtu %d", sp, l.Attrs().MTU)
		}
	}
	if _, err := os.Stat("/var/run/netns/" + netNS); err != nil {
		t.Fatal(err)
	}
}
