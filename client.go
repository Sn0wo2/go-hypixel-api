package hypixel

import (
	"cmp"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
)

type Client struct {
	BaseURL        string
	APIKey         string
	HTTPClient     *http.Client
	RateLimit      *RateLimit
	PreRequestHook func(req *http.Request) (Response, error)
	Callback       func(req *http.Request, resp Response, err error) (Response, error)
}

func NewClient(apiKey string) *Client {
	return &Client{APIKey: apiKey, RateLimit: &RateLimit{}}
}

func (c *Client) Get(ctx context.Context, r Request) (resp Response, err error) {
	u, err := url.Parse(cmp.Or(c.BaseURL, "https://api.hypixel.net/v2/"))
	if err != nil {
		return Response{}, err
	}

	u = u.JoinPath(r.Path)
	q := u.Query()

	for k, vs := range r.Query {
		for _, v := range vs {
			if v != "" {
				q.Add(k, v)
			}
		}
	}

	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Response{}, err
	}

	maps.Copy(req.Header, r.Header)

	var limit *RateLimit

	if r.Auth {
		req.Header.Set("Api-Key", c.APIKey)

		limit = c.RateLimit
	}

	if c.PreRequestHook != nil {
		if resp, err = c.PreRequestHook(req); err != nil || resp.Status != 0 {
			return resp, err
		}
	}

	if c.Callback != nil {
		defer func() { resp, err = c.Callback(req, resp, err) }()
	}

	if err = limit.wait(ctx); err != nil {
		return Response{}, err
	}

	res, err := cmp.Or(c.HTTPClient, http.DefaultClient).Do(req)
	if err != nil {
		return Response{}, err
	}

	defer func() { _ = res.Body.Close() }()

	limit.update(res.Header, res.StatusCode)

	resp = Response{Header: res.Header, Status: res.StatusCode}
	resp.Content, err = io.ReadAll(res.Body)

	return resp, err
}

type Request struct {
	Path   string
	Query  url.Values
	Header http.Header
	Auth   bool
}

type Response struct {
	Header  http.Header
	Status  int
	Content []byte
}

func (r Response) Decode[T any]() (T, error) {
	var v T

	err := json.Unmarshal(r.Content, &v)

	return v, err
}
