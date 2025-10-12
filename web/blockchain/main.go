package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/CloudComputingTeamProject/NoodleHead-F25/web/blockchain/chain"
)

var teamName = os.Getenv("TEAM_NAME")
var teamAccountID = os.Getenv("TEAM_ACCOUNT_ID")
var rsaN = os.Getenv("RSA_N")
var rsaE = os.Getenv("RSA_E")
var rsaD = os.Getenv("RSA_D")

// parseHTTPReq parse an HTTP request and return the extracted blockchain request
func parseHTTPReq(httpReq *http.Request) (chain.Request, error) {
	var req chain.Request

	encodedReq := httpReq.URL.Query().Get("cc")
	if encodedReq == "" {
		return req, fmt.Errorf("missing cc parameter")
	}

	compressedReq, err := base64.URLEncoding.DecodeString(encodedReq)
	if err != nil {
		return req, fmt.Errorf(
			"error decoding HTTP request cc payload: %v",
			err,
		)
	}

	reader, err := zlib.NewReader(bytes.NewReader(compressedReq))
	if err != nil {
		return req, fmt.Errorf("error creating zlib reader: %v", err)
	}

	decompressedReq, err := io.ReadAll(reader)
	if err != nil {
		return req, fmt.Errorf(
			"error reading from zlib reader: %v",
			err,
		)
	}
	if err := reader.Close(); err != nil {
		return req, fmt.Errorf("error closing zlib reader: %v", err)
	}

	if err := json.Unmarshal(decompressedReq, &req); err != nil {
		return req, fmt.Errorf(
			"error unmarshal JSON to blockchain request: %v",
			err,
		)
	}

	return req, nil
}

// httpBlockChainReqHandler handles requests to HTTP /blockchain endpoint
//
// It first extract the blockchain request from the HTTP request, process the
// request, then respond the request according to process result
func httpBlockChainReqHandler(w http.ResponseWriter, r *http.Request) {
	req, err := parseHTTPReq(r)
	if err != nil {
		response := fmt.Sprintf("%s,%s\nINVALID: %v", teamName, teamAccountID, err)
		if _, e := w.Write([]byte(response)); e != nil {
			panic(fmt.Sprintf("Error writing response: %v", e))
		}
		return
	}

	rsaNInt, err := strconv.Atoi(rsaN)
	if err != nil {
		panic(fmt.Sprintf("Invalid RSA N: %v", rsaN))
	}
	rsaEInt, err := strconv.Atoi(rsaE)
	if err != nil {
		panic(fmt.Sprintf("Invalid RSA E: %v", rsaE))
	}
	rsaDInt, err := strconv.Atoi(rsaD)
	if err != nil {
		panic(fmt.Sprintf("Invalid RSA D: %v", rsaD))
	}

	updatedReq, err := chain.Handle(&req, &chain.RSA{
		N: int64(rsaNInt),
		E: int64(rsaEInt),
		D: int64(rsaDInt),
	})
	if err != nil {
		response := fmt.Sprintf("%s,%s\nINVALID: %v", teamName, teamAccountID, err)
		if _, e := w.Write([]byte(response)); e != nil {
			panic(fmt.Sprintf("Error writing response: %v", e))
		}
		return
	}
	updatedReq.NewTx = nil
	updatedReq.NewTarget = ""

	responseJSON, err := json.Marshal(updatedReq)
	if err != nil {
		panic(fmt.Sprintf(
			"Failed to marshal blockchain request to JSON: %v",
			err,
		))
	}

	// Write encoded response
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)
	if _, err := writer.Write(responseJSON); err != nil {
		panic(fmt.Sprintf("Error writing response: %v", err))
	}
	if err := writer.Close(); err != nil {
		panic(fmt.Sprintf("Error closing zlib writer: %v", err))
	}
	encoded := base64.URLEncoding.EncodeToString(buf.Bytes())

	response := fmt.Sprintf("%s,%s\n%s", teamName, teamAccountID, encoded)
	if _, err := w.Write([]byte(response)); err != nil {
		panic(fmt.Sprintf("Error writing response: %v", err))
	}
}

func main() {
	port := flag.Int("port", 8080, "Port to listen on")

	http.HandleFunc("/blockchain", httpBlockChainReqHandler)

	log.Printf("Starting blockchain service on port %v", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", *port), nil))
}
