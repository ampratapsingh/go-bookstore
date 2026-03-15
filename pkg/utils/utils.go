package utils

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
)

//main function of this file is unmarshalling the body
//In Go (Golang), unmarshalling is the process of converting data in a structured format (such as a JSON-encoded []byte slice) into Go data structures, like structs, maps, or slices. It is the reverse operation of marshalling. 


func ParseBody(r *http.Request, x interface{}){
	if body, err := ioutil.ReadAll(r.Body); err == nil{
		if err := json.Unmarshal([]byte(body), x); err != nil{
			return
		}
	}
}