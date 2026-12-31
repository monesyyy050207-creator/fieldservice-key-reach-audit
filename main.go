package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	client, err := NewInfraiClient()
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/audit", func(w http.ResponseWriter, r *http.Request) {
		keys, err := client.ListKeys(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		orders := []WorkOrder{{ID: "WO-1042", PhotoRefs: []string{"photo-before", "photo-after"}, Dispatch: "assigned", FollowUp: "replace seal", UpdatedAt: time.Now().UTC()}}
		markdown := fmt.Sprintf("# Field-service review\n\nWork order %s is %s. Follow-up: %s.", orders[0].ID, orders[0].Dispatch, orders[0].FollowUp)
		document, err := client.RenderReview(r.Context(), markdown)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		answer := map[string]any{"keys": keys, "work_orders": orders, "review_document": document}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(answer)
	})
	addr := ":" + os.Getenv("PORT")
	if addr == ":" {
		addr = ":8080"
	}
	log.Printf("field-service audit listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
