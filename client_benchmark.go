package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"os"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	pb "go-api-benchmarking/feature"
)

// benchmarkGRPC tests gRPC performance
func benchmarkGRPC(b *testing.B, addr string, secure bool) {
	var opts []grpc.DialOption
	if !secure {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	} else {
		certPool := x509.NewCertPool()
		cert, err := os.ReadFile("cert.pem")
		if err != nil {
			b.Fatal(err)
		}
		if !certPool.AppendCertsFromPEM(cert) {
			b.Fatal("Failed to append cert")
		}
		creds := credentials.NewClientTLSFromCert(certPool, "")
		opts = append(opts, grpc.WithTransportCredentials(creds))
	}
	conn, err := grpc.Dial(addr, opts...)
	if err != nil {
		b.Fatal(err)
	}
	defer conn.Close()
	c := pb.NewFeatureServiceClient(conn)

	ctx := context.Background()
	_, _ = c.GetFeature(ctx, &pb.GetFeatureRequest{Name: "test-feature"})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := c.GetFeature(ctx, &pb.GetFeatureRequest{Name: "test-feature"})
		if err != nil {
			b.Fatal(err)
		}
	}
}

// benchmarkHTTP tests HTTP/HTTPS
func benchmarkHTTP(b *testing.B, addr string, secure bool) {
	client := &http.Client{}
	if secure {
		client.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		}
	}
	url := addr + "/feature?name=test-feature"
	resp, _ := client.Get(url)
	if resp != nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := client.Get(url)
		if err != nil {
			b.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
}

func BenchmarkGRPCPlain(b *testing.B)  { benchmarkGRPC(b, "localhost:50051", false) }
func BenchmarkGRPCSecure(b *testing.B) { benchmarkGRPC(b, "localhost:50051", true) }
func BenchmarkHTTP(b *testing.B)       { benchmarkHTTP(b, "http://localhost:8080", false) }
func BenchmarkHTTPS(b *testing.B)      { benchmarkHTTP(b, "https://localhost:8443", true) }
