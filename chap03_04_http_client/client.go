package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"time"
)

type pkgData struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type pkgRegisterResult struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

func fetchPackageData(client *http.Client, url string) ([]pkgData, error) {
	var packages []pkgData
	r, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()

	if r.Header.Get("Content-Type") != "application/json" {
		return packages, nil
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return packages, err
	}
	return packages, json.Unmarshal(data, &packages)
}

func createMultiPartMessage(name, version, filename string, fileContent io.Reader) ([]byte, string, error) {
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)

	fw, err := mw.CreateFormField("name")
	if err != nil {
		return nil, "", err
	}
	fmt.Fprint(fw, name)

	fw, err = mw.CreateFormField("version")
	if err != nil {
		return nil, "", err
	}
	fmt.Fprint(fw, version)

	fw, err = mw.CreateFormFile("filedata", filename)
	if err != nil {
		return nil, "", err
	}
	if _, err = io.Copy(fw, fileContent); err != nil {
		return nil, "", err
	}
	if err = mw.Close(); err != nil {
		return nil, "", err
	}
	return b.Bytes(), mw.FormDataContentType(), nil
}
