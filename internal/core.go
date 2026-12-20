package internal

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
)

type createRoutingRuleReq struct {
	DomainName      string   `json:"domainName"`
	Prefix          bool     `json:"prefix"`
	MatchUser       string   `json:"matchUser"`
	TargetAddresses []string `json:"targetAddresses"`
	Catchall        bool     `json:"catchall"`
}

func createNewRoute(token, domain, prefix, forwardEmail string) error {
	body, _ := json.Marshal(createRoutingRuleReq{
		DomainName:      domain,
		Prefix:          false,
		MatchUser:       prefix,
		TargetAddresses: []string{forwardEmail},
		Catchall:        false,
	})

	req, err := http.NewRequest("POST", "https://purelymail.com/api/v0/createRoutingRule", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Purelymail-Api-Token", token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	err = resp.Body.Close()
	if err != nil {
		return err
	}

	return nil
}
