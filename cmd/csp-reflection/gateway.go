package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/grandcat/zeroconf"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func gateway() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	entries := make(chan *zeroconf.ServiceEntry)

	go func() {
		for entry := range entries {
			if len(entry.AddrIPv4) == 0 {
				continue
			}
			ip := entry.AddrIPv4[0].String()
			port := entry.Port
			fmt.Printf("🛰️ Found service: %s at %s:%d\n", entry.Instance, ip, port)
			go discoverMethods(ip, port)
		}
	}()

	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		log.Fatalf("Failed to initialize resolver: %v", err)
	}

	log.Println("🔍 Browsing for gRPC devices...")
	go func() {
		// Keep browsing indefinitely
		if err := resolver.Browse(ctx, "_grpc._tcp", "local.", entries); err != nil {
			log.Fatalf("Browse failed: %v", err)
		}
	}()

	// Wait as long as you want — 5s or indefinitely
	time.Sleep(5 * time.Second)
	cancel()

}

// discoverMethods connects to the gRPC server and lists all service and method names.
func discoverMethods(ip string, port int) {
	target := fmt.Sprintf("%s:%d", ip, port)
	conn, err := grpc.Dial(target, grpc.WithInsecure())
	if err != nil {
		log.Printf("Failed to connect to %s: %v", target, err)
		return
	}
	defer conn.Close()

	stub := grpc_reflection_v1.NewServerReflectionClient(conn)
	stream, err := stub.ServerReflectionInfo(context.Background())
	if err != nil {
		log.Printf("Reflection not supported on %s: %v", target, err)
		return
	}

	// Request the list of services
	req := &grpc_reflection_v1.ServerReflectionRequest{
		MessageRequest: &grpc_reflection_v1.ServerReflectionRequest_ListServices{
			ListServices: "*",
		},
	}
	if err := stream.Send(req); err != nil {
		log.Printf("Failed to send reflection request to %s: %v", target, err)
		return
	}

	resp, err := stream.Recv()
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.Unimplemented {
			log.Printf("🚫 %s does not support reflection", target)
			return
		}
		log.Printf("Failed to receive reflection response from %s: %v", target, err)
		return
	}

	services := resp.GetListServicesResponse().Service
	if len(services) == 0 {
		log.Printf("No services found on %s", target)
		return
	}

	fmt.Printf("✅ Services discovered on %s:\n", target)
	for _, svc := range services {
		fmt.Printf("Service: %s\n", svc.Name)

		// Request FileDescriptor for each service to extract method names
		fdReq := &grpc_reflection_v1.ServerReflectionRequest{
			MessageRequest: &grpc_reflection_v1.ServerReflectionRequest_FileContainingSymbol{
				FileContainingSymbol: svc.Name,
			},
		}
		if err := stream.Send(fdReq); err != nil {
			log.Printf("Failed to request descriptor for %s: %v", svc.Name, err)
			continue
		}
		fdResp, err := stream.Recv()
		if err != nil {
			log.Printf("Failed to receive descriptor for %s: %v", svc.Name, err)
			continue
		}

		fds := fdResp.GetFileDescriptorResponse().FileDescriptorProto
		for _, fd := range fds {
			file := &descriptorpb.FileDescriptorProto{}
			if err := proto.Unmarshal(fd, file); err != nil {
				log.Printf("Failed to unmarshal descriptor: %v", err)
				continue
			}
			for _, svcDesc := range file.GetService() {
				for _, method := range svcDesc.GetMethod() {
					fmt.Printf("  • %s\n", method.GetName())
				}
			}
		}
	}
}
