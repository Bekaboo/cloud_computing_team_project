package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/CloudComputingTeamProject/NoodleHead-F25/web/qrcode/qrcode"
)

var teamName = os.Getenv("TEAM_NAME")
var teamAccountID = os.Getenv("TEAM_ACCOUNT_ID")
var authServiceURL = os.Getenv("AUTH_SERVICE_URL")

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
//  2. Send decoded data in qrcode to the authentication server for
//     authentication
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
			http.StatusInternalServerError,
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

	// Send request to authentication server with decoded text for
	// authentication
	jsonData, err := json.Marshal(map[string]any{
		"team_name":      teamName,
		"timestamp":      timestampInt,
		"decoded_qrcode": decodedQRCode,
	})
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Error handling qrcode decode request: %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	resp, err := http.Post(
		fmt.Sprintf("%s/rest_auth", authServiceURL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Error handling qrcode decode request: %v", err),
			http.StatusInternalServerError,
		)
		return
	}
	defer func() {
		if e := resp.Body.Close(); e != nil {
			panic(fmt.Sprintf("Failed to close response body: %v", e))
		}
	}()

	if resp.StatusCode != http.StatusOK {
		http.Error(
			w,
			fmt.Sprintf(
				"Error handling qrcode decode request: auth server returned status %d",
				resp.StatusCode,
			),
			http.StatusInternalServerError,
		)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf(
				"Error handling qrcode decode request: failed to read response body: %v",
				err,
			),
			http.StatusInternalServerError,
		)
		return
	}

	var result map[string]any
	if err = json.Unmarshal(body, &result); err != nil {
		http.Error(
			w,
			fmt.Sprintf(
				"Error handling qrcode decode request: failed to parse response: %v",
				err,
			),
			http.StatusInternalServerError,
		)
		return
	}

	if msg, ok := result["message"].(string); ok && msg != "SUCCESS" {
		http.Error(
			w,
			fmt.Sprintf(
				"Error handling qrcode decode request: authentication rejected: %s",
				msg,
			),
			http.StatusInternalServerError,
		)
		return
	}

	token, ok := result["token"].(string)
	if !ok {
		http.Error(
			w,
			"Error handling qrcode decode request: token not found in response",
			http.StatusInternalServerError,
		)
		return
	}

	_, err = fmt.Fprintf(w, "%s,%s\n%s", teamName, teamAccountID, token)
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

	http.HandleFunc("/qrcode", httpQRCodeReqHandler)

	log.Printf("Starting qrcode service on port %v", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", *port), nil))
}
