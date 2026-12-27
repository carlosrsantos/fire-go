package explorer

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/firestore/apiv1/firestorepb"
	"google.golang.org/api/option"
	"google.golang.org/genproto/googleapis/type/latlng"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type measuringFirestore struct {
	firestorepb.UnimplementedFirestoreServer
	requests chan *firestorepb.CommitRequest
}

func (s *measuringFirestore) Commit(_ context.Context, req *firestorepb.CommitRequest) (*firestorepb.CommitResponse, error) {
	s.requests <- req
	response := &firestorepb.CommitResponse{}
	for range req.Writes {
		response.WriteResults = append(response.WriteResults, &firestorepb.WriteResult{UpdateTime: timestamppb.Now()})
	}
	return response, nil
}

func TestCommitSizeMatchesFirestoreSDK(t *testing.T) {
	t.Setenv("FIRESTORE_EMULATOR_HOST", "")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	service := &measuringFirestore{requests: make(chan *firestorepb.CommitRequest, 1)}
	firestorepb.RegisterFirestoreServer(server, service)
	go server.Serve(listener)
	defer server.Stop()
	conn, err := grpc.NewClient("passthrough:///firestore-test",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client, err := firestore.NewClientWithDatabase(ctx, "demo-firego", "banco-teste", option.WithGRPCConn(conn))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	items := []BatchItem{
		{Document: client.Doc("lojas/sp/produtos/um"), Fields: map[string]any{
			"boolean": false, "integer": int64(-42), "double": 42.0, "name": strings.Repeat("ç", 90), "empty": "",
			"bytes": []byte{1, 2, 3}, "emptyBytes": []byte{}, "reference": client.Doc("lojas/sp"),
			"array": []any{nil, map[string]any{"nested": int64(42)}, []byte{}}, "map": map[string]any{},
			"date": time.Date(1969, 12, 31, 22, 30, 0, 123456000, time.UTC), "geo": &latlng.LatLng{Latitude: 90, Longitude: 0},
		}},
		{Document: client.Doc("lojas/rj"), Fields: map[string]any{}},
	}
	if err := CommitBatch(ctx, client, items); err != nil {
		t.Fatal(err)
	}
	req := <-service.requests
	if len(req.Writes) != len(items) {
		t.Fatal("quantidade de gravações inesperada")
	}
	size := CommitBaseSize("projects/demo-firego/databases/banco-teste")
	for i, item := range items {
		if pc := req.Writes[i].CurrentDocument; pc == nil || pc.GetExists() {
			t.Fatal("precondição de criação ausente")
		}
		size += CommitCreateSize(item.Document.Path, item.Fields)
	}
	if actual := proto.Size(req); size != actual {
		t.Fatalf("tamanho calculado %d, SDK %d", size, actual)
	}
}
