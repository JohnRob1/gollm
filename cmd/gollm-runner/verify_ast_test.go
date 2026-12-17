package main

import "testing"

func TestVerifyWantSubsAST(t *testing.T) {
	t.Run("accepts gofmt column alignment and var-based field assignment", func(t *testing.T) {
		code := `package p
type EmailAddress struct { Email string; IsActivated, IsPrimary bool }
type APIEmail struct { Email string; Verified, Primary bool }
func ToEmail(e EmailAddress) APIEmail {
	// gollm:tier3-review (qwen3): verify generated mapping
	return APIEmail{
		Email:    e.Email,
		Verified: e.IsActivated,
		Primary:  e.IsPrimary,
	}
}`
		wants := []string{"Email: e.Email", "Verified: e.IsActivated", "Primary: e.IsPrimary"}
		if !verifyWantSubsAST(code, wants) {
			t.Fatalf("expected gofmt-aligned struct literal to pass AST verification")
		}
	})

	t.Run("rejects wrong field mapping even with valid Go syntax", func(t *testing.T) {
		code := `package p
type EmailAddress struct { Email string; IsActivated, IsPrimary bool }
type APIEmail struct { Email string; Verified, Primary bool }
func ToEmail(e EmailAddress) APIEmail {
	return APIEmail{
		Email:    e.Email,
		Verified: e.IsPrimary,
		Primary:  e.IsActivated,
	}
}`
		wants := []string{"Email: e.Email", "Verified: e.IsActivated", "Primary: e.IsPrimary"}
		if verifyWantSubsAST(code, wants) {
			t.Fatalf("expected swapped field mapping to be rejected by AST verification")
		}
	})

	t.Run("accepts append-based slice build and custom range variable name", func(t *testing.T) {
		code := `package p
type CommitID string
type Tree struct { SHA CommitID }
type Commit struct { SHA *CommitID; Tree *Tree; Parents []*Commit }
type CreateCommitBody struct { Tree *CommitID; Parents []CommitID }
func AssembleCommit(c Commit) CreateCommitBody {
	var parents []CommitID
	for _, p := range c.Parents {
		parents = append(parents, *p.SHA)
	}
	return CreateCommitBody{
		Tree:    &c.Tree.SHA,
		Parents: parents,
	}
}`
		wants := []string{"c.Tree.SHA", "*item.SHA", "make([]CommitID, len(c.Parents))"}
		if !verifyWantSubsAST(code, wants) {
			t.Fatalf("expected append + custom loop variable to pass AST verification")
		}
	})

	t.Run("accepts map indexing without capacity hint and custom loop variable", func(t *testing.T) {
		code := `package p
type User struct { ID int64; Name string }
func IndexUsers(users []*User) map[int64]*User {
	m := make(map[int64]*User)
	for _, u := range users {
		m[u.ID] = u
	}
	return m
}`
		wants := []string{"make(map[int64]*User, len(users))", "[item.ID] = item"}
		if !verifyWantSubsAST(code, wants) {
			t.Fatalf("expected make(map[int64]*User) + custom loop var to pass AST verification")
		}
	})
}
