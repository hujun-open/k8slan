package v1beta1

import (
	"strings"
	"testing"
)

func strPtr(s string) *string { return &s }

func i32Ptr(v int32) *int32 { return &v }

func validSpec() LANSpec {
	return LANSpec{
		NS:         strPtr("knlvrf"),
		BridgeName: strPtr("br1"),
		VxLANName:  strPtr("vx1"),
		VNI:        i32Ptr(1),
		VxLANGrp:   strPtr("ff02::14"),
		SpokeList:  []string{"s1"},
	}
}

func TestLANSpecValidateLocalOnly(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*LANSpec)
		wantErr string
	}{
		{name: "distributed", mutate: func(*LANSpec) {}},
		{name: "local only without vxlan fields", mutate: func(s *LANSpec) {
			s.LocalOnly = true
			s.VxLANName, s.VNI, s.VxLANGrp = nil, nil, nil
		}},
		{name: "explicit localOnly false still requires vxlan", mutate: func(s *LANSpec) {
			s.LocalOnly = false
			s.VxLANName, s.VNI, s.VxLANGrp = nil, nil, nil
		}, wantErr: "required unless localOnly"},
		{name: "distributed without vxlan fields", mutate: func(s *LANSpec) {
			s.VxLANName, s.VNI, s.VxLANGrp = nil, nil, nil
		}, wantErr: "required unless localOnly"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := validSpec()
			tt.mutate(&spec)
			err := spec.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate() error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}
