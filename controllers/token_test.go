package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sort"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestShouldReturnParseError(t *testing.T) {
	jsonString := []byte("malformed json")

	_, err := ParseExtraClaims(jsonString)
	assert.Error(t, err, "Malformed json should return error")

}

func TestParseJson(t *testing.T) {
	oidValue := "b213-61024b63a7ea"
	arrValue := "some-value"

	jsonString := []byte(`{"oid":"` + oidValue + `", "arr_elem_key":["` + arrValue + `","foo"]}`)

	result, err := ParseExtraClaims(jsonString)

	if assert.NoError(t, err) {
		assert.Equal(t, oidValue, result["oid"], "Simple json elements should be parsed")

		arrElements := extractArrayElement(result)
		assert.True(t, contains(arrElements, arrValue), "Json array should be parsed")
	}

}

func contains(s []string, searchterm string) bool {
	sort.Strings(s)
	i := sort.SearchStrings(s, searchterm)
	return i < len(s) && s[i] == searchterm
}

func extractArrayElement(result map[string]interface{}) []string {
	var items []string

	object := reflect.ValueOf(result["arr_elem_key"])
	for i := 0; i < object.Len(); i++ {
		s := fmt.Sprint(object.Index(i).Interface())
		items = append(items, s)
	}

	return items
}

func TestToken(t *testing.T) {
	t.Run("On correct query params the token should be received in a json struct", func(t *testing.T) {
		params := url.Values{
			"redirect_uri":  {"http://example.com"},
			"client_id":     {"1234"},
			"grant_type":    {"client_credential"},
			"code":          {"code"},
			"client_secret": {"secret"},
		}
		req := httptest.NewRequest(http.MethodGet, "http://localhost/?"+params.Encode(), nil)
		rec := httptest.NewRecorder()
		if !assert.NoError(t, Token(echo.New().NewContext(req, rec))) {
			return
		}
		assert.Equal(t, http.StatusOK, rec.Code)
		var response TokenOKResponse
		if assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response)) {
			assert.NotEmpty(t, response.AccessToken)
			assert.Equal(t, response.AccessToken, response.IDToken)
			assert.Equal(t, "Bearer", response.TokenType)
		}
	})
}
