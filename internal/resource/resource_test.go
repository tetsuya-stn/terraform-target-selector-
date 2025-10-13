package resource

import (
	"reflect"
	"testing"
)

func TestGroupResourcesByType(t *testing.T) {
	tests := []struct {
		name      string
		resources []string
		want      map[string][]string
	}{
		{
			name: "basic grouping",
			resources: []string{
				"aws_instance.web",
				"aws_instance.app",
				"aws_s3_bucket.logs",
				"aws_vpc.main",
			},
			want: map[string][]string{
				"aws_instance":  {"aws_instance.web", "aws_instance.app"},
				"aws_s3_bucket": {"aws_s3_bucket.logs"},
				"aws_vpc":       {"aws_vpc.main"},
			},
		},
		{
			name: "resources with modules",
			resources: []string{
				"module.vpc.aws_vpc.main",
				"module.vpc.aws_subnet.public",
				"aws_security_group.web",
			},
			want: map[string][]string{
				"module":             {"module.vpc.aws_vpc.main", "module.vpc.aws_subnet.public"},
				"aws_security_group": {"aws_security_group.web"},
			},
		},
		{
			name:      "empty resources",
			resources: []string{},
			want:      map[string][]string{},
		},
		{
			name: "single resource",
			resources: []string{
				"aws_instance.test",
			},
			want: map[string][]string{
				"aws_instance": {"aws_instance.test"},
			},
		},
		{
			name: "resources with invalid format",
			resources: []string{
				"aws_instance.web",
				"invalid_resource",
				"aws_s3_bucket.logs",
			},
			want: map[string][]string{
				"aws_instance":  {"aws_instance.web"},
				"aws_s3_bucket": {"aws_s3_bucket.logs"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GroupResourcesByType(tt.resources)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GroupResourcesByType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGroupResourcesByType_Consistency(t *testing.T) {
	resources := []string{
		"aws_instance.web1",
		"aws_instance.web2",
		"aws_s3_bucket.logs",
	}

	// 同じ入力で複数回実行して一貫性をテスト
	result1 := GroupResourcesByType(resources)
	result2 := GroupResourcesByType(resources)

	if !reflect.DeepEqual(result1, result2) {
		t.Errorf("GroupResourcesByType() is not consistent across multiple calls")
	}
}

func BenchmarkGroupResourcesByType(b *testing.B) {
	resources := make([]string, 100)
	for i := 0; i < 100; i++ {
		resources[i] = "aws_instance.web" + string(rune(i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GroupResourcesByType(resources)
	}
}
