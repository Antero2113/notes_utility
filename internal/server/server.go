package server

import (
	"google.golang.org/grpc"
	"log"
	"net"
	"notes_utility/internal/storage"
	notespb "notes_utility/proto"
	"os"
	"os/signal"
	"syscall"
)

func Run(addr string, dbPath string) {
	st, err := storage.NewSQLite(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	handler := NewHandler(st)

	notespb.RegisterNotesServiceServer(grpcServer, handler)

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	grpcServer.GracefulStop()
}