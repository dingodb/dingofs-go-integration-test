package cases

import (
	"os"
	"testing"
)

func TestDefinitionRejectsLegacyExecutionOverrides(t *testing.T) {
	b, err := os.ReadFile("definitions/data/remount_persistence.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"requirements: {capabilities: [client.remount]}", "requirements: {same_filesystem: false}", "requirements: {consistency_contracts: [close-to-open]}", "requirements: {cache_members: [member1]}", "roles: {client1: {required: true}}"} {
		input := string(b) + "\n" + value + "\n"
		if _, err := ParseDefinition("test.yaml", []byte(input)); err == nil {
			t.Fatalf("accepted %s", value)
		}
	}
}
