package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Config Constant
const (
	TotalUsers   = 20
	TargetItemID = 1
	TargetQty    = 10
	APIBaseURL   = "http://localhost:8080"
)

type ReserveItemPayload struct {
	ItemID   int64 `json:"item_id"`
	Quantity int   `json:"quantity"`
}

type AuthPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func main() {
	var wg sync.WaitGroup
	tokens := make([]string, 0, TotalUsers)

	fmt.Printf(">>> 1. SETUP: Registering and Logging in %d users...\n", TotalUsers)

	// 1. Setup Phase: Create Users & Get Tokens
	for i := 1; i <= TotalUsers; i++ {
		email := fmt.Sprintf("stress_test_%d@example.com", time.Now().UnixNano()+int64(i)) // Unique email
		password := "password123"

		// Register
		registerUser(email, password)

		// Login
		token := loginUser(email, password)
		if token != "" {
			tokens = append(tokens, token)
			fmt.Printf("User %d ready (Token acquired)\n", i)
		}
	}

	fmt.Printf("\n>>> 2. ATTACK: Starting concurrency test on Item %d...\n", TargetItemID)
	time.Sleep(1 * time.Second) // Breath before attack

	// 2. Attack Phase: Concurrent Reservations
	startSignal := make(chan struct{}) // The "Starting Pistol"

	for i, token := range tokens {
		wg.Add(1)
		go func(t string, uid int) {
			defer wg.Done()

			// Wait for the starting signal
			<-startSignal

			reserveItem(int64(TargetItemID), TargetQty, t, uid)
		}(token, i+1)
	}

	fmt.Println(">>> 3... 2... 1... GO!")
	close(startSignal) // Release all goroutines at once!

	wg.Wait()
	fmt.Println("\n>>> TEST FINISHED.")
}

func registerUser(email, password string) {
	payload := AuthPayload{Email: email, Password: password}
	b, _ := json.Marshal(payload)

	resp, err := http.Post(APIBaseURL+"/auth/register", "application/json", bytes.NewBuffer(b))
	if err != nil {
		fmt.Printf("Register error: %v\n", err)
		return
	}
	defer resp.Body.Close()
	// Ignore error if user already exists, just proceed to login
}

func loginUser(email, password string) string {
	payload := AuthPayload{Email: email, Password: password}
	b, _ := json.Marshal(payload)

	resp, err := http.Post(APIBaseURL+"/auth/login", "application/json", bytes.NewBuffer(b))
	if err != nil {
		fmt.Printf("Login error: %v\n", err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Login failed for %s: Status %s\n", email, resp.Status)
		return ""
	}

	var res LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		fmt.Printf("Decode token error: %v\n", err)
		return ""
	}
	return res.Token
}

func reserveItem(itemID int64, quantity int, token string, userID int) {
	// wg handled by caller wrapper

	url := APIBaseURL + "/reservations"
	payload := ReserveItemPayload{ItemID: itemID, Quantity: quantity}
	b, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("[User %d] Request Error: %v\n", userID, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusCreated {
		fmt.Printf("[SUCCESS] [User %d] - Response: %s\n", userID, resp.Status)
	} else {
		fmt.Printf("[FAILED]  [User %d] - Response: %s\n", userID, resp.Status)
	}
}
