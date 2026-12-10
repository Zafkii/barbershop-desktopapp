package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// doJSON ejecuta una petición contra el servidor y valida el código de estado.
func (c *Client) doJSON(method, path string, body any) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewBuffer(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token := c.Token(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		errData, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(errData))
	}
	return resp, nil
}

// List obtiene todos los registros de un endpoint (barbers, clients, services, sales...).
func (c *Client) List(endpoint string) ([]map[string]any, error) {
	resp, err := c.doJSON("GET", "/"+endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rows []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return rows, nil
}

// Create inserta un registro nuevo en el endpoint indicado.
func (c *Client) Create(endpoint string, payload map[string]any) error {
	resp, err := c.doJSON("POST", "/"+endpoint, payload)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// Update modifica el registro con el id indicado (PUT /endpoint/id).
func (c *Client) Update(endpoint string, id int, payload map[string]any) error {
	resp, err := c.doJSON("PUT", "/"+endpoint+"/"+strconv.Itoa(id), payload)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// Delete elimina el registro con el id indicado (DELETE /endpoint/id).
func (c *Client) Delete(endpoint string, id int) error {
	resp, err := c.doJSON("DELETE", "/"+endpoint+"/"+strconv.Itoa(id), nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
