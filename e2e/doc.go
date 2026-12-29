// Package e2e tests against the real Zalo, by hand only. The tests need the build tag e2e and a saved session, so
// "go test ./..." and CI never run them:
//
//	ZCA_SESSION=~/.zca/session.json ZCA_GROUP=<id of a test group> go test -tags e2e -v -count=1 ./e2e
//
// They log in, read lists, and send a text to the account's own cloud chat and to ZCA_GROUP. They change nothing else,
// and print counts and ids of their own messages, never names or texts. Zalo Web must be closed.
package e2e
