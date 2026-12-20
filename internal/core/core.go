package core

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
)

type createRoutingRuleReq struct {
	DomainName      string   `json:"domainName"`
	Prefix          bool     `json:"prefix"`
	MatchUser       string   `json:"matchUser"`
	TargetAddresses []string `json:"targetAddresses"`
	Catchall        bool     `json:"catchall"`
}

func CreateNewRoute(token, domain, prefix, forwardEmail string) error {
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

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			panic(err)
		}
	}(resp.Body)

	var out struct {
		Type    string `json:"type"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.UnmarshalRead(resp.Body, &out); err != nil {
		return fmt.Errorf("decoding response (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Type == "error" {
		return fmt.Errorf("api error (status %d): %s %s", resp.StatusCode, out.Code, out.Message)
	}
	return nil
}
