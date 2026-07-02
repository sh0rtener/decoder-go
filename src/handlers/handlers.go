package handlers

import (
	"decoder-api/lib/decoder"
	"decoder-api/lib/responses"
	"encoding/json"
	"html/template"
	"net/http"
)

func EncodeStringHandler(rw http.ResponseWriter, r *http.Request) {
	rw.Header().Set("Content-Type", "application/json")

	input := r.URL.Query().Get("text")

	if input == "" {
		json.NewEncoder(rw).Encode(responses.NewBadRequest("'Text' field is required"))

		return
	}

	encoder := decoder.Base64Decoder{}
	result, err := encoder.Encode(input)

	if err != nil {

		json.NewEncoder(rw).Encode(responses.NewServerError())

		return
	}

	json.NewEncoder(rw).Encode(responses.NewSuccess(result))
}

func DecodeStringHandler(rw http.ResponseWriter, r *http.Request) {
	rw.Header().Set("Content-Type", "application/json")

	input := r.URL.Query().Get("text")

	if input == "" {
		json.NewEncoder(rw).Encode(responses.NewBadRequest("'Text' field is required"))

		return
	}

	encoder := decoder.Base64Decoder{}
	result, err := encoder.Decode(input)

	if err != nil {

		json.NewEncoder(rw).Encode(responses.NewServerError())

		return
	}

	json.NewEncoder(rw).Encode(responses.NewSuccess(result))
}

func IndexHandler(rw http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("static/templates/index.html")
	tmpl.Execute(rw, nil)
}
