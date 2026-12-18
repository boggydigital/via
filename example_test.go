package via_test

import (
	"fmt"
	"net/url"

	"github.com/boggydigital/via"
)

func ExampleServer_Cmd() {

	s := via.NewServer("myapp", via.BuiltinHelp)

	s.Cmd("backup", func(u *url.URL) error {
		fmt.Println(u)
		return nil
	}).
		Param("id", via.OptDefaultArg).
		Param("slug", via.OptMultiple)

	if err := s.Serve([]string{"backup", "1", "--slug", "a", "b"}); err != nil {
		fmt.Println("error:", err)
		return
	}

	// Output: cli://via/backup?id=1&slug=a&slug=b
}

func ExampleServer_DefaultCmd() {

	s := via.NewServer("myapp", via.BuiltinHelp)

	s.DefaultCmd("backup", func(u *url.URL) error {
		fmt.Println(u)
		return nil
	}).
		Param("id", via.OptDefaultArg, via.OptMultiple)

	if err := s.Serve([]string{"1", "2"}); err != nil {
		fmt.Println("error:", err)
		return
	}

	// Output: cli://via/backup?id=1&id=2
}

func ExampleCommand_Describe() {

	s := via.NewServer("myapp", via.BuiltinHelp)

	s.Cmd("cleanup", func(u *url.URL) error { return nil }).
		Param("id", via.OptDefaultArg, via.OptMultiple).
		Param("os", via.OptMultiple, via.OptEnv, via.Values("Windows", "macOS", "Linux")).
		Describe("Clean up old files", map[string]string{
			"id": "the id",
			"os": "the operating system",
		})
}
