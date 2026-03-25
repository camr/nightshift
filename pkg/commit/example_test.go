package commit_test

import (
	"fmt"

	"github.com/marcus/nightshift/pkg/commit"
)

func ExampleParse() {
	cm, err := commit.Parse("feat(api): add user authentication")
	if err != nil {
		panic(err)
	}
	fmt.Println(cm.Type)
	fmt.Println(cm.Scope)
	fmt.Println(cm.Subject)
	// Output:
	// feat
	// api
	// add user authentication
}

func ExampleNormalize() {
	out, err := commit.Normalize("fix: resolve  login  redirect")
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// fix: resolve  login  redirect
}

func ExampleCommitMessage_Format() {
	cm := &commit.CommitMessage{
		Type:    commit.TypeFeat,
		Scope:   "auth",
		Subject: "add OAuth2 support",
	}
	fmt.Println(cm.Format())
	// Output:
	// feat(auth): add OAuth2 support
}

func ExampleCommitMessage_Validate() {
	cm := &commit.CommitMessage{
		Type:    commit.TypeFeat,
		Subject: "add new endpoint",
	}
	if err := cm.Validate(); err != nil {
		fmt.Println("invalid:", err)
	} else {
		fmt.Println("valid")
	}
	// Output:
	// valid
}

func ExampleIsValidType() {
	fmt.Println(commit.IsValidType("feat"))
	fmt.Println(commit.IsValidType("unknown"))
	// Output:
	// true
	// false
}
