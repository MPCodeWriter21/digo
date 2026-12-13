package open

import "testing"

func TestCommandPerOS(t *testing.T) {
	cases := []struct {
		goos string
		name string
		args []string
	}{
		{goos: "windows", name: "cmd", args: []string{"/c", "start", "", `C:\data\file.txt`}},
		{goos: "darwin", name: "open", args: []string{"/data/file.txt"}},
		{goos: "linux", name: "xdg-open", args: []string{"/data/file.txt"}},
	}
	for _, test := range cases {
		name, args, ok := Command(test.goos, test.args[len(test.args)-1])
		if !ok {
			t.Fatalf("%s not supported", test.goos)
		}
		if name != test.name {
			t.Fatalf("%s name = %q, want %q", test.goos, name, test.name)
		}
		if len(args) != len(test.args) {
			t.Fatalf("%s args = %v, want %v", test.goos, args, test.args)
		}
		for index := range args {
			if args[index] != test.args[index] {
				t.Fatalf("%s args = %v, want %v", test.goos, args, test.args)
			}
		}
	}
	if _, _, ok := Command("plan9", "x"); ok {
		t.Fatal("plan9 reported support")
	}
}
