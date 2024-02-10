package client

import (
	"github.com/axiomhq/axiom-go/axiom"
	"log"
)

var eventClient *axiom.Client

func init() {
	var err error
	eventClient, err = axiom.NewClient()
	if err != nil {
		log.Fatalln(err)
	}
}
