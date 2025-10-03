package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"

	"github.com/grandcat/zeroconf"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

type IEDServer struct {
	UnimplementedIEDServiceServer
}

func (s *IEDServer) GetStatus(ctx context.Context, req *StatusRequest) (*StatusResponse, error) {
	return &StatusResponse{
		State:       "ON",
		Temperature: 36.5,
		Voltage:     230.0,
	}, nil
}

func (s *IEDServer) SetVoltage(ctx context.Context, req *VoltageRequest) (*VoltageResponse, error) {
	return &VoltageResponse{
		Success: true,
		Message: fmt.Sprintf("Voltage set to %.2fV", req.Voltage),
	}, nil
}

func (s *IEDServer) SetCurrent(ctx context.Context, req *CurrentRequest) (*CurrentResponse, error) {
	return &CurrentResponse{
		Success: true,
		Message: fmt.Sprintf("Current set to %.2fA", req.Current),
	}, nil
}

func (s *IEDServer) SetPower(ctx context.Context, req *CurrentRequest) (*CurrentResponse, error) {
	return &CurrentResponse{
		Success: true,
		Message: fmt.Sprintf("Power set to %.2fW", req.Current),
	}, nil
}

func (s *IEDServer) GetVoltage(ctx context.Context, empty *Empty) (*VoltageRequest, error) {
	return &VoltageRequest{
		Voltage: 230.0,
	}, nil
}

func (s *IEDServer) GetCurrent(ctx context.Context, empty *Empty) (*CurrentRequest, error) {
	return &CurrentRequest{
		Current: 5.0,
	}, nil
}

func (s *IEDServer) GetPower(ctx context.Context, empty *Empty) (*CurrentRequest, error) {
	return &CurrentRequest{
		Current: 1150.0,
	}, nil
}

// listRPCs lists all registered gRPC services and their methods.

func listRPCs() []string {
	var services []string
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		for i := 0; i < fd.Services().Len(); i++ {
			svc := fd.Services().Get(i)
			for j := 0; j < svc.Methods().Len(); j++ {
				m := svc.Methods().Get(j)
				services = append(services, fmt.Sprintf("%s.%s", svc.FullName(), m.Name()))
			}
		}
		return true
	})
	return services
}

func chunkTXT(key, value string, maxLen int) []string {
	var chunks []string
	for len(value) > 0 {
		// Find a safe cut point (not in middle of word)
		chunkLen := maxLen - len(key) - 2 // room for key and '='
		if chunkLen > len(value) {
			chunkLen = len(value)
		}
		chunk := value[:chunkLen]
		value = value[chunkLen:]
		chunks = append(chunks, fmt.Sprintf("%s=%s", key, chunk))
	}
	return chunks
}

func server(portArg int) {
	port := portArg
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	iedName := "IED-" + strconv.Itoa(port%3+1) // IED-1, IED-2, IED-3, ...
	grpcServer := grpc.NewServer()
	RegisterIEDServiceServer(grpcServer, &IEDServer{})
	reflection.Register(grpcServer)

	// Advertise via mDNS
	rpcs := strings.Join(listRPCs(), ",")
	txtRecords := []string{"reflection=true"}
	txtRecords = append(txtRecords, chunkTXT("rpcs", rpcs, 255)...)

	server, err := zeroconf.Register(
		iedName,
		"_grpc._tcp",
		"local.",
		port,
		txtRecords,
		nil,
	)

	if err != nil {
		log.Fatalf("Failed to register mDNS: %v", err)
	}
	defer server.Shutdown()

	log.Printf("IED gRPC server running on :%d", port)
	grpcServer.Serve(lis)
}
