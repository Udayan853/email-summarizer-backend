package utils

import (
	"errors"
	"strings"
	"net/http"
	"encoding/json"
	"fmt"
)

func respond(w http.ResponseWriter, statusCode int, payload any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if payload != nil{
		json.NewEncoder(w).Encode(payload)
	}
}

func RespondWithError(w http.ResponseWriter, statusCode int, params any){
	respond(w, statusCode, params)
}

func RespondWithJSON(w http.ResponseWriter, statusCode int, params any){
	respond(w, statusCode, params)
}

func GetBearerToken(header http.Header) (string,error){
	fmt.Println(header)
	tokens, present := header["Authorization"]
	if(!present){
		return "", errors.New("Authorization header absent")
	}

	for _, cur := range tokens{
		targetToken, present := strings.CutPrefix(cur, "Bearer ")
		if(present){
			return targetToken, nil 
		}
	}
	
	return "", errors.New("Bearer token absent")
}
