package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	pb "github.com/CloudComputingTeamProject/NoodleHead-F25/web/qrcode/proto"
	"github.com/CloudComputingTeamProject/NoodleHead-F25/web/qrcode/qrcode"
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
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

// httpQRCodeReqHandler dispatches between encode and decode based on ?type=
func httpQRCodeReqHandler(w http.ResponseWriter, r *http.Request) {
	reqType := r.URL.Query().Get("type")
	if reqType == "" {
		http.Error(
			w,
			"Error handling qrcode request: missing required query parameters: type",
			http.StatusBadRequest,
		)
		return
	}

	switch reqType {
	case "encode":
		httpQRCodeEncodeReqHandler(w, r)
	case "decode":
		httpQRCodeDecodeReqHandler(w, r)
	default:
		http.Error(
			w,
			"Error handling qrcode request: invalid request type (must be 'encode' or 'decode')",
			http.StatusBadRequest,
		)
	}
}

func httpQRCodeEncodeReqHandler(w http.ResponseWriter, r *http.Request) {
	data := r.URL.Query().Get("data")
	if data == "" {
		http.Error(
			w,
			"Error handling qrcode encode request: missing required request parameter: data",
			http.StatusBadRequest,
		)
		return
	}

	encoded, err := qrcode.Encode(data)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Error handling qrcode encode request: %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	_, err = fmt.Fprintf(w, "%s,%s\n%s", teamName, teamAccountID, encoded)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Error handling qrcode encode request: failed to write response: %v", err),
			http.StatusInternalServerError,
		)
	}
}

// httpQRCodeDecodeReqHandler handles 'decode' requests:
//  1. Decode the qrcode in the request
//  2. Send decoded data in qrcode to the authentication server via gRPC
func httpQRCodeDecodeReqHandler(w http.ResponseWriter, r *http.Request) {
	// Decode qrcode
	data := r.URL.Query().Get("data")
	if data == "" {
		http.Error(
			w,
			"Error handling qrcode decode request: missing required request parameter: data",
			http.StatusBadRequest,
		)
		return
	}

	timestamp := r.URL.Query().Get("timestamp")
	if timestamp == "" {
		http.Error(
			w,
			"Error handling qrcode decode request: missing required parameter: timestamp",
			http.StatusBadRequest,
		)
		return
	}

	timestampInt, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Error handling qrcode decode request: timestamp is not a valid number: %v", err),
			http.StatusBadRequest,
		)
		return
	}

	decodedQRCode, err := qrcode.Decode(data)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Error handling qrcode decode request: decode failed: %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	// Send request to authentication server via gRPC
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := grpcClient.Auth(ctx, &pb.AuthRequest{
		TeamName:      teamName,
		Timestamp:     timestampInt,
		DecodedQrcode: decodedQRCode,
	})
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Error handling qrcode decode request: gRPC call failed: %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	if resp.Message != "Success" {
		http.Error(
			w,
			fmt.Sprintf(
				"Error handling qrcode decode request: authentication rejected: %s",
				resp.Message,
			),
			http.StatusInternalServerError,
		)
		return
	}

	if resp.Token == "" {
		http.Error(
			w,
			"Error handling qrcode decode request: token not found in response",
			http.StatusInternalServerError,
		)
		return
	}

	_, err = fmt.Fprintf(w, "%s,%s\n%s", teamName, teamAccountID, resp.Token)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf(
				"Error handling qrcode decode request: failed to write response: %v",
				err,
			),
			http.StatusInternalServerError,
		)
		return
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

	http.HandleFunc("/qrcode/health", healthHandler)
	http.HandleFunc("/qrcode", httpQRCodeReqHandler)

	log.Printf("Starting qrcode service on port %v", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", *port), nil))
}
