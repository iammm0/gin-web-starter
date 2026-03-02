package scs

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"log"
	"sort"
	"strings"

	"gin-web-starter/third_party/scs-go-sdk/sohucs"
)

var b64 = base64.StdEncoding

// ----------------------------------------------------------------------------
// S3CSsigning (http://goo.gl/G1LrK)

var scsParamsToSign = map[string]bool{
	"acl":                          true,
	"delete":                       false,
	"location":                     true,
	"logging":                      false,
	"notification":                 false,
	"policy":                       false,
	"requestPayment":               false,
	"response-content-type":        false,
	"response-content-language":    false,
	"response-expires":             false,
	"response-cache-control":       false,
	"response-content-disposition": false,
	"response-content-encoding":    false,
}

func sign(auth sohucs.Auth, method, canonicalPath string, params, headers map[string][]string) {
	if debug {
		log.Println("sign input paramater")
		log.Println("Auth:", auth)
		log.Println("method:", method)
		log.Println("canonicalPath:", canonicalPath)
		log.Println("params:", params)
		log.Println("headers:", headers)
	}

	var md5, ctype, date, xsohucs string
	var xsohucsDate bool
	var sarray []string

	if auth.SecretKey == "" {
		return
	}

	for k, v := range headers {
		k = strings.ToLower(k)
		switch k {
		case "content-md5":
			md5 = v[0]
		case "content-type":
			ctype = v[0]
		case "date":
			if !xsohucsDate {
				date = v[0]
			}
		default:
			if strings.HasPrefix(k, "x-scs-") {
				vall := strings.Join(v, ",")
				sarray = append(sarray, k+":"+vall)
				if k == "x-scs-date" {
					xsohucsDate = true
					date = ""
				}
			}
		}
	}

	if len(sarray) > 0 {
		sort.StringSlice(sarray).Sort()
		xsohucs = strings.Join(sarray, "\n") + "\n"
	}

	expires := false
	if v, ok := params["Expires"]; ok {
		// Query string request authentication alternative.
		expires = true
		date = v[0]
		params["SOHUCSAccessKeyId"] = []string{auth.AccessKey}
	}

	sarray = sarray[0:0]
	for k, v := range params {
		if scsParamsToSign[k] {
			for _, vi := range v {
				if vi == "" {
					sarray = append(sarray, k)
				} else {
					// "When signing you do not encode these values."
					sarray = append(sarray, k+"="+vi)
				}
			}
		}
	}
	if len(sarray) > 0 {
		sort.StringSlice(sarray).Sort()
		canonicalPath = canonicalPath + "?" + strings.Join(sarray, "&")
	}

	payload := strings.ToLower(method) + "\n" + md5 + "\n" + ctype + "\n" + date + "\n" + xsohucs + canonicalPath
	if debug {
		log.Println("origin string to be encode")
		log.Println("method:", method)
		log.Println("md5:", md5)
		log.Println("content-type:", ctype)
		log.Println("date:", date)
		log.Println("x-scs:", xsohucs)
		log.Println("canonicalPath:", canonicalPath)
	}
	hash := hmac.New(sha1.New, []byte(auth.SecretKey))
	hash.Write([]byte(payload))
	signature := make([]byte, b64.EncodedLen(hash.Size()))
	b64.Encode(signature, hash.Sum(nil))

	if expires {
		params["Signature"] = []string{string(signature)}
	} else {
		headers["Authorization"] = []string{"" + auth.AccessKey + ":" + string(signature)}
	}

	if debug {
		log.Printf("Signature payload: %q", payload)
		log.Printf("Signature: %q", signature)
	}
}

func cdnSign(auth sohucs.Auth, method, canonicalPath string, params, headers map[string][]string) {
	if debug {
		log.Println("sign input paramater")
		log.Println("Auth:", auth)
		log.Println("method:", method)
		log.Println("canonicalPath:", canonicalPath)
		log.Println("params:", params)
		log.Println("headers:", headers)
	}

	var md5, ctype, date, xsohucs string
	var xsohucsDate bool
	var sarray []string

	if auth.SecretKey == "" {
		return
	}

	for k, v := range headers {
		k = strings.ToLower(k)
		switch k {
		case "content-md5":
			md5 = v[0]
		case "content-type":
			ctype = v[0]
		case "date":
			if !xsohucsDate {
				date = v[0]
			}
		default:
			if strings.HasPrefix(k, "x-scs-") {
				vall := strings.Join(v, ",")
				sarray = append(sarray, k+":"+vall)
				if k == "x-scs-date" {
					xsohucsDate = true
					date = ""
				}
			}
		}
	}

	if len(sarray) > 0 {
		sort.StringSlice(sarray).Sort()
		xsohucs = strings.Join(sarray, "\n") + "\n"
	}

	expires := false
	if v, ok := params["Expires"]; ok {
		// Query string request authentication alternative.
		expires = true
		date = v[0]
		params["SOHUCSAccessKeyId"] = []string{auth.AccessKey}
	}

	sarray = sarray[0:0]
	for k, v := range params {
		if scsParamsToSign[k] {
			for _, vi := range v {
				if vi == "" {
					sarray = append(sarray, k)
				} else {
					// "When signing you do not encode these values."
					sarray = append(sarray, k+"="+vi)
				}
			}
		}
	}
	if len(sarray) > 0 {
		sort.StringSlice(sarray).Sort()
		canonicalPath = canonicalPath + "?" + strings.Join(sarray, "&")
	}

	payload := "get" + "\n" + "\n" + ctype + "\n" + date + "\n" + "/account/"
	if debug {
		log.Println("origin string to be encode")
		log.Println("method:", method)
		log.Println("md5:", md5)
		log.Println("content-type:", ctype)
		log.Println("date:", date)
		log.Println("x-scs:", xsohucs)
		log.Println("canonicalPath:", canonicalPath)
	}
	hash := hmac.New(sha1.New, []byte(auth.SecretKey))
	hash.Write([]byte(payload))
	signature := make([]byte, b64.EncodedLen(hash.Size()))
	b64.Encode(signature, hash.Sum(nil))

	if expires {
		params["Signature"] = []string{string(signature)}
	} else {
		headers["Authorization"] = []string{"" + auth.AccessKey + ":" + string(signature)}
	}

	if debug {
		log.Printf("Signature payload: %q", payload)
		log.Printf("Signature: %q", signature)
	}
}
