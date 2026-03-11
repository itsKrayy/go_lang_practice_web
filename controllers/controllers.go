package controllers

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/itsKrayy/go_practice_web/models"
)

type Response struct {
	result               string `json:"result"`
	models.SignedRTUData `json:"data"`
}

type TimeData struct {
	Time int64 `json:"time"`
}

type TimeResponse struct {
	Result  string   `json:"result"`
	Payload TimeData `json:"payload"`
}

type Response1 struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

type Payload struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ValveData struct {
	DeviceId         string `json:"device_id"`
	Current_Position int32  `json:"current_position"`
	Status           string `json:"status"`
	Mode             string `json:"mode"`
	UpdatedAt        int64  `json:"updated_at"`
}

// type Response struct {
// 	result string
// 	any
// }

func Greetings(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello World!")
}

func DataRet(w http.ResponseWriter, r *http.Request) {
	user := models.User{
		Name:  "John",
		Age:   24,
		Email: "example@gmail.com",
	}

	data, _ := json.Marshal(user)

	fmt.Fprint(w, string(data))
}

func GetJSON(w http.ResponseWriter, r *http.Request) {
	// Ensure it's a GET request
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Sample data to return
	// response := Response1{
	// 	Message: "Hello from the Go server!",
	// 	Status:  "Hello World!",
	// }

	res := ValveData{
		DeviceId:         "1234",
		Current_Position: 45,
		Status:           "pending",
		Mode:             "auto",
		UpdatedAt:        time.Now().Unix(),
	}

	// Set the content type to application/json
	w.Header().Set("Content-Type", "application/json")

	// Encode response to JSON and write to response writer
	if err := json.NewEncoder(w).Encode(res); err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
	}
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Unable to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Print raw JSON string (optional)
	fmt.Println("Raw JSON Body:", string(body))

	// Parse JSON into struct
	var data Payload
	if err := json.Unmarshal(body, &data); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// Print the decoded struct to the console
	// fmt.Printf("Received Name: %s\n", data.Name)
	// fmt.Printf("Received Email: %s\n", data.Email)

	// Respond to client
	w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(map[string]string{
	// 	"status":  "received",
	// 	"message": "JSON payload processed successfully",
	// })
	fmt.Fprint(w, "Hello World!")
}

func SubmitRTUData(w http.ResponseWriter, r *http.Request) {
	var data models.SignedRTUData
	// var data any

	if r.Method != http.MethodPost {
		http.Error(w, "Invalid Request Method", http.StatusBadRequest)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&data)

	if err != nil {
		http.Error(w, "Invalid JSON Format", http.StatusBadRequest)
		return
	}

	fmt.Printf("Received: %+v", data)

	rawResData, err := json.Marshal(models.RawRTUData{
		RTU_ID:    data.RTU_ID,
		PublicKey: data.PublicKey,
		Data:      data.Data,
	})

	// fmt.Printf("\ndata: %v \n", string(rawResData))

	if err != nil {
		fmt.Printf("Unable to read Raw Request Data")
		http.Error(w, "Unable to read Raw Request Data", http.StatusBadRequest)
		return
	}

	publicKeysBytes, err := hex.DecodeString(data.PublicKey)

	if err != nil {
		fmt.Printf("Invalid Public Key")
		http.Error(w, "Invalid Public Key", http.StatusBadRequest)
		return
	}

	signatureBytes, err := hex.DecodeString(data.Signature)

	fmt.Printf("\nPublic Keys: %v \ndata: %v \n", string(publicKeysBytes), string(rawResData))

	if err != nil {
		fmt.Printf("Invalid Signature")
		http.Error(w, "Invalid Signature", http.StatusBadRequest)
		return
	}

	isEntryValid := ed25519.Verify(publicKeysBytes, signatureBytes, rawResData)

	if !isEntryValid {
		result := Response{
			"Error",
			data,
		}

		fmt.Printf("Not Valid Signature\n")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(result)
		return
	}

	fmt.Printf("Valid Signature\n")

	result := Response{
		"ok",
		data,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func GetServerTime(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid Request Type", http.StatusBadRequest)
		return
	}

	currentTime := time.Now().Unix()

	resultPayload := TimeResponse{
		"ok",
		TimeData{currentTime},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resultPayload)

}
