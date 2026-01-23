package role_test

import (
	"fmt"
	"log"
	"os"

	"github.com/ther1d/shell_gpt/internal/role"
)

func ExampleCreateDefaults() {
	tmpDir, _ := os.MkdirTemp("", "roles")
	defer os.RemoveAll(tmpDir)

	if err := role.CreateDefaults(tmpDir); err != nil {
		log.Fatal(err)
	}

	roles, _ := role.List(tmpDir)
	fmt.Printf("Created %d default roles\n", len(roles))
	// Output: Created 4 default roles
}

func ExampleRole_ApplyVariables() {
	r := &role.Role{
		Name: "Example",
		Role: "Shell: {{.shell}}, OS: {{.os}}",
	}

	vars := map[string]string{
		"shell": "bash",
		"os":    "Ubuntu 22.04",
	}

	if err := r.ApplyVariables(vars); err != nil {
		log.Fatal(err)
	}

	fmt.Println(r.Role)
	// Output: Shell: bash, OS: Ubuntu 22.04
}

func ExampleGet() {
	tmpDir, _ := os.MkdirTemp("", "roles")
	defer os.RemoveAll(tmpDir)

	role.CreateDefaults(tmpDir)

	defaultRole, err := role.Get(role.RoleDefault, tmpDir)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(defaultRole.Name)
	// Output: ShellGPT
}
