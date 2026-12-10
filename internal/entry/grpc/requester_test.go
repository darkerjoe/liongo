package grpc

import (
	"context"
	"testing"
)

func TestRequester(t *testing.T) {
	request, err := (Requester{}).Project(context.Background(), Request{
		Method: "/task.Task/Read", Authority: "task",
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Entry != "grpc" || request.Operation != "/task.Task/Read" || request.Authority != "task" {
		t.Fatalf("request=%+v", request)
	}
	if _, err := (Requester{}).Project(context.Background(), "x"); err == nil {
		t.Fatal("non-request should fail")
	}
}
