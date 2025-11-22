package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	pb "github.com/CloudComputingTeamProject/NoodleHead-F25/web/qrcode/proto"
	"github.com/CloudComputingTeamProject/NoodleHead-F25/web/qrcode/qrcode"
	"github.com/valyala/fasthttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var teamName = os.Getenv("TEAM_NAME")
var teamAccountID = os.Getenv("TEAM_ACCOUNT_ID")
var authServiceURL = os.Getenv("AUTH_SERVICE_URL")

var grpcClient pb.AuthServiceClient
var grpcConn *grpc.ClientConn

// initGRPCClient initializes the gRPC client connection
func initGRPCClient() error {
	var err error
	grpcConn, err = grpc.NewClient(
		authServiceURL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to auth service: %v", err)
	}
	grpcClient = pb.NewAuthServiceClient(grpcConn)
	return nil
}

// healthHandler handles health check requests
func healthHandler(ctx *fasthttp.RequestCtx) {
	ctx.SetStatusCode(fasthttp.StatusOK)
	fmt.Fprint(ctx, "OK")
}

// httpQRCodeReqHandler dispatches between encode and decode based on ?type=
func httpQRCodeReqHandler(ctx *fasthttp.RequestCtx) {
	reqType := string(ctx.QueryArgs().Peek("type"))
	if reqType == "" {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		fmt.Fprint(ctx, "Error handling qrcode request: missing required query parameters: type")
		return
	}

	switch reqType {
	case "encode":
		httpQRCodeEncodeReqHandler(ctx)
	case "decode":
		httpQRCodeDecodeReqHandler(ctx)
	default:
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		fmt.Fprint(ctx, "Error handling qrcode request: invalid request type (must be 'encode' or 'decode')")
	}
}

func httpQRCodeEncodeReqHandler(ctx *fasthttp.RequestCtx) {
	data := string(ctx.QueryArgs().Peek("data"))
	if data == "" {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		fmt.Fprint(ctx, "Error handling qrcode encode request: missing required request parameter: data")
		return
	}

	encoded, err := qrcode.Encode(data)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		fmt.Fprintf(ctx, "Error handling qrcode encode request: %v", err)
		return
	}

	_, err = fmt.Fprintf(ctx, "%s,%s\n%s", teamName, teamAccountID, encoded)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		fmt.Fprintf(ctx, "Error handling qrcode encode request: failed to write response: %v", err)
	}
}

// httpQRCodeDecodeReqHandler handles 'decode' requests:
//  1. Decode the qrcode in the request
//  2. Send decoded data in qrcode to the authentication server via gRPC
func httpQRCodeDecodeReqHandler(ctx *fasthttp.RequestCtx) {
	// Decode qrcode
	data := string(ctx.QueryArgs().Peek("data"))
	if data == "" {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		fmt.Fprint(ctx, "Error handling qrcode decode request: missing required request parameter: data")
		return
	}

	timestamp := string(ctx.QueryArgs().Peek("timestamp"))
	if timestamp == "" {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		fmt.Fprint(ctx, "Error handling qrcode decode request: missing required parameter: timestamp")
		return
	}

	timestampInt, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		fmt.Fprintf(ctx, "Error handling qrcode decode request: timestamp is not a valid number: %v", err)
		return
	}

	decodedQRCode, err := qrcode.Decode(data)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		fmt.Fprintf(ctx, "Error handling qrcode decode request: decode failed: %v", err)
		return
	}

	// Send request to authentication server via gRPC
	grpcCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := grpcClient.Auth(grpcCtx, &pb.AuthRequest{
		TeamName:      teamName,
		Timestamp:     timestampInt,
		DecodedQrcode: decodedQRCode,
	})
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		fmt.Fprintf(ctx, "Error handling qrcode decode request: gRPC call failed: %v", err)
		return
	}

	if resp.Message != "Success" {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		fmt.Fprintf(ctx, "Error handling qrcode decode request: authentication rejected: %s", resp.Message)
		return
	}

	if resp.Token == "" {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		fmt.Fprint(ctx, "Error handling qrcode decode request: token not found in response")
		return
	}

	_, err = fmt.Fprintf(ctx, "%s,%s\n%s", teamName, teamAccountID, resp.Token)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		fmt.Fprintf(ctx, "Error handling qrcode decode request: failed to write response: %v", err)
		return
	}
}

func requestHandler(ctx *fasthttp.RequestCtx) {
	path := string(ctx.Path())

	switch path {
	case "/qrcode/health":
		healthHandler(ctx)
	case "/qrcode":
		httpQRCodeReqHandler(ctx)
	default:
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		fmt.Fprint(ctx, "Not Found")
	}
}

func main() {
	port := flag.Int("port", 8080, "Port to listen on")
	flag.Parse()

	// Initialize gRPC client
	if err := initGRPCClient(); err != nil {
		log.Fatalf("Failed to initialize gRPC client: %v", err)
	}
	defer grpcConn.Close()

	log.Printf("Starting qrcode service on port %v with fasthttp", *port)
	log.Fatal(fasthttp.ListenAndServe(fmt.Sprintf(":%v", *port), requestHandler))
}
