package cfn

import (
	"strings"
	"testing"
)

func TestTemplate_ToYAML(t *testing.T) {
	tpl := NewTemplate("test stack")
	tpl.AddResource("MyDB", Resource{
		Type: "AWS::RDS::DBInstance",
		Properties: map[string]interface{}{
			"DBInstanceIdentifier": "my-sql-instance",
			"Engine":               "sqlserver-se",
		},
	})

	out, err := tpl.ToYAML()
	if err != nil {
		t.Fatalf("ToYAML: %v", err)
	}
	s := string(out)
	for _, want := range []string{
		"AWSTemplateFormatVersion: \"2010-09-09\"",
		"Description: test stack",
		"MyDB:",
		"Type: AWS::RDS::DBInstance",
		"DBInstanceIdentifier: my-sql-instance",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("output missing %q\n---\n%s", want, s)
		}
	}
}

func TestTemplate_ToJSON(t *testing.T) {
	tpl := NewTemplate("test")
	tpl.AddResource("X", Resource{Type: "AWS::Foo::Bar"})
	out, err := tpl.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	if !strings.Contains(string(out), `"Type": "AWS::Foo::Bar"`) {
		t.Errorf("missing type in JSON output: %s", out)
	}
}
