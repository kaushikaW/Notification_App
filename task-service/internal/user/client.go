package user

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)


type Client struct {

	BaseURL string

	HttpClient *http.Client
}



func NewClient(baseURL string) *Client {

	return &Client{

		BaseURL: baseURL,

		HttpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}



func (c *Client) GetUser(
	ctx context.Context,
	id int64,
) (*UserResponse,error){


	url := fmt.Sprintf(
		"%s/api/auth/users/%d",
		c.BaseURL,
		id,
	)


	req,err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return nil,err
	}


	resp,err := c.HttpClient.Do(req)


	if err != nil {
		return nil,err
	}


	defer resp.Body.Close()



	if resp.StatusCode != http.StatusOK {

		return nil,fmt.Errorf(
			"auth service returned status %d",
			resp.StatusCode,
		)
	}



	var apiResponse APIResponse


	err=json.NewDecoder(resp.Body).Decode(&apiResponse)


	if err != nil {
		return nil,err
	}



	if !apiResponse.Success {

		return nil,fmt.Errorf(
			"user not found",
		)
	}



	return &apiResponse.Data,nil
}