package net

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMakeSendRequestReportsWalletErrors(t *testing.T) {
	reply := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(reply))
	}))
	defer server.Close()
	client := NewRPCClient(server.URL)

	reply = `{"error":"Insufficient balance"}`
	if _, err := client.MakeSendRequest("a", "b", "1", "id", "wallet"); err == nil {
		t.Fatal("expected an error")
	}
	reply = `{"block":"ABC"}`
	response, err := client.MakeSendRequest("a", "b", "1", "id", "wallet")
	if err != nil || response.Block != "ABC" {
		t.Fatalf("got %v %v", response, err)
	}
}
