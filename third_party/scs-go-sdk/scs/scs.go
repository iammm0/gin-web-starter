package scs

import (
	"bytes"
	"gin-web-starter/third_party/scs-go-sdk/scsdebug"
	"gin-web-starter/third_party/scs-go-sdk/sohucs"
	"gin-web-starter/third_party/scs-go-sdk/utils"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const debug = scsdebug.Debug

var isPrintBody = false

type SCS struct {
	sohucs.Auth
	sohucs.Region
	HTTPClient func() *http.Client

	private byte

	tmp_body []byte
}

type Bucket struct {
	*SCS
	Name         string
	CreationDate string
	Region       string
}

type Owner struct {
	ID          string
	DisplayName string
}

var attempts = sohucs.AttemptStrategy{
	Min:   5,
	Total: 5 * time.Second,
	Delay: 200 * time.Millisecond,
}

func New(auth sohucs.Auth, region sohucs.Region) *SCS {
	return &SCS{
		Auth:    auth,
		Region:  region,
		private: 0,
		HTTPClient: func() *http.Client {
			return http.DefaultClient
		},
	}
}

func (scs *SCS) Bucket(name string) *Bucket {
	name = strings.ToLower(name)
	return &Bucket{scs, name, "", ""}
}

// The ListBucketsResp type holds the results of a List buckets operation.
type ListBucketsResp struct {
	Buckets []Bucket `xml:">Bucket"`
}

func (scs *SCS) ListBuckets() (result *ListBucketsResp, err error) {
	req := &request{
		path: "/",
	}

	result = &ListBucketsResp{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = scs.query(req, result)
		if !shouldRetry(err) {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	// set SCS instance on buckets
	for i := range result.Buckets {
		result.Buckets[i].SCS = scs
	}
	return result, nil
}

func (b *Bucket) GetBucketLocation() (region *sohucs.Region, err error) {
	// analysis url scheme
	tmp_url, err := url.Parse(b.SCS.SCSEndpoint)
	if err != nil {
		return nil, err
	}
	scheme := tmp_url.Scheme

	// prepare request
	params := map[string][]string{
		"location": {""},
	}
	req := &request{
		bucket: b.Name,
		path:   "/",
		params: params,
	}

	err = b.SCS.prepare(req)
	if err != nil {
		return
	}

	// request
	for attempt := attempts.Start(); attempt.Next(); {
		resp, err := b.SCS.run(req, nil)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		if err != nil {
			return &sohucs.BJCNC, err
		}
		// analysis result
		if len(resp.Header["X-Scs-Location"]) > 0 {
			regionRef, ok := sohucs.Regions[strings.TrimSuffix(resp.Header["X-Scs-Location"][0], ".scs.sohucs.com")]
			if !ok {
				errors.New(" Server return region Url failed")
				return &sohucs.Region{"tmp", scheme + "://" + resp.Header["X-Scs-Location"][0], ""}, nil
			}
			return &regionRef, nil
		} else {
			err := errors.New(" Server return region Url failed")
			return &sohucs.BJCNC, err
		}
	}
	panic("unreachable")
}

func (b *Bucket) PutBucket() error {
	req := &request{
		method: "PUT",
		bucket: b.Name,
		path:   "/",
	}
	return b.SCS.query(req, nil)
}

func (b *Bucket) DelBucket() (err error) {
	req := &request{
		method: "DELETE",
		bucket: b.Name,
		path:   "/",
	}
	for attempt := attempts.Start(); attempt.Next(); {
		err = b.SCS.query(req, nil)
		if !shouldRetry(err) {
			break
		}
	}
	return err
}

func (b *Bucket) Get(path string) (data []byte, err error) {
	body, err := b.GetReader(path)
	if err != nil {
		return nil, err
	}
	data, err = ioutil.ReadAll(body)
	body.Close()
	return data, err
}

func (b *Bucket) GetReader(path string) (rc io.ReadCloser, err error) {
	resp, err := b.GetResponse(path)
	if resp != nil {
		return resp.Body, err
	}
	return nil, err
}

func (b *Bucket) GetResponse(path string) (*http.Response, error) {
	return b.GetResponseParams(path, nil, 0, -1)
}

func (b *Bucket) GetResponseParams(path string, params url.Values, rangestart, rangeEnd int64) (*http.Response, error) {
	var headers map[string][]string
	if rangestart == 0 && rangeEnd == -1 {
		headers = map[string][]string{}
	} else {
		headers = map[string][]string{
			"Range": {fmt.Sprintf("bytes=%d-%d", rangestart, rangeEnd)},
		}
	}

	req := &request{
		bucket:  b.Name,
		path:    path,
		params:  params,
		headers: headers,
	}
	err := b.SCS.prepare(req)
	if err != nil {
		return nil, err
	}
	for attempt := attempts.Start(); attempt.Next(); {
		resp, err := b.SCS.run(req, nil)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		if err != nil {
			return nil, err
		}
		return resp, nil
	}
	panic("unreachable")
}

func (b *Bucket) Head(path string) (*http.Response, error) {
	req := &request{
		method: "HEAD",
		bucket: b.Name,
		path:   path,
	}
	err := b.SCS.prepare(req)
	if err != nil {
		return nil, err
	}
	for attempt := attempts.Start(); attempt.Next(); {
		resp, err := b.SCS.run(req, nil)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		if err != nil {
			return nil, err
		}
		return resp, nil
	}
	panic("unreachable")
}

func (b *Bucket) Put(path string, data []byte, contType string) error {
	body := bytes.NewBuffer(data)
	return b.PutReader(path, body, int64(len(data)), contType)
}

func (b *Bucket) PutHeader(path string, data []byte, customHeaders map[string][]string) error {
	body := bytes.NewBuffer(data)
	return b.PutReaderHeader(path, body, int64(len(data)), customHeaders)
}

// PutReader inserts an object into the SCS bucket by consuming data
// from r until EOF.
func (b *Bucket) PutReader(path string, r io.Reader, length int64, contType string) error {
	headers := map[string][]string{
		"Content-Length": {strconv.FormatInt(length, 10)},
		"Content-Type":   {contType},
	}
	req := &request{
		method:  "PUT",
		bucket:  b.Name,
		path:    path,
		headers: headers,
		payload: r,
	}
	return b.SCS.query(req, nil)
}

func (b *Bucket) PutReaderHeader(path string, r io.Reader, length int64, customHeaders map[string][]string) error {
	// Default headers
	headers := map[string][]string{
		"Content-Length": {strconv.FormatInt(length, 10)},
		"Content-Type":   {"application/text"},
	}

	// Override with custom headers
	for key, value := range customHeaders {
		headers[key] = value
	}

	req := &request{
		method:  "PUT",
		bucket:  b.Name,
		path:    path,
		headers: headers,
		payload: r,
	}
	return b.SCS.query(req, nil)
}

func (b *Bucket) Copy(oldPath, newPath string) error {
	if !strings.HasPrefix(oldPath, "/") {
		oldPath = "/" + oldPath
	}

	req := &request{
		method: "PUT",
		bucket: b.Name,
		path:   newPath,
		headers: map[string][]string{
			"x-scs-copy-source": {sohucsEscape("/" + b.Name + oldPath)},
		},
	}

	err := b.SCS.prepare(req)
	if err != nil {
		return err
	}

	for attempt := attempts.Start(); attempt.Next(); {
		_, err = b.SCS.run(req, nil)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		if err != nil {
			return err
		}
		return nil
	}
	panic("unreachable")
}

func (b *Bucket) Del(path string) error {
	req := &request{
		method: "DELETE",
		bucket: b.Name,
		path:   path,
	}
	return b.SCS.query(req, nil)
}

func (b *Bucket) Rename(oldObject string, newObject string) (err error) {
	req := &request{
		method: "PUT",
		bucket: b.Name,
		path:   oldObject,
		params: url.Values{
			"internal-rename": nil,
			"newObjectName":   {newObject},
		},
	}
	for attempt := attempts.Start(); attempt.Next(); {
		err = b.SCS.query(req, nil)
		if !shouldRetry(err) {
			break
		}
	}
	return err
}

// The ListResp type holds the results of a List bucket operation.
type ListResp struct {
	Name       string
	Prefix     string
	Delimiter  string
	Marker     string
	NextMarker string
	MaxKeys    int

	IsTruncated    bool
	Contents       []Key
	CommonPrefixes []string `xml:">Prefix"`
}

// The Key type represents an item stored in an SCS bucket.
type Key struct {
	Key          string
	LastModified string
	Size         int64
	// ETag gives the hex-encoded MD5 sum of the contents,
	// surrounded with double-quotes.
	ETag         string
	StorageClass string
	Owner        Owner
}

func (b *Bucket) List(prefix, delim, marker string, max int) (result *ListResp, err error) {
	params := map[string][]string{
		"prefix":    {prefix},
		"delimiter": {delim},
		"marker":    {marker},
	}
	if max != 0 {
		params["max-keys"] = []string{strconv.FormatInt(int64(max), 10)}
	}
	req := &request{
		bucket: b.Name,
		params: params,
	}
	isPrintBody = true
	result = &ListResp{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = b.SCS.query(req, result)
		if !shouldRetry(err) {
			break
		}
	}
	isPrintBody = false
	if err != nil {
		return nil, err
	}
	return result, nil
}

type ResponseType uint

const (
	kXmlBody = ResponseType(iota)
	kIgnoreResponse
	kJsonBody
	kMetaHeader
	kHeaderAndJsonBody
	kFunc
)

type ResponseFunc func(*http.Response) error

type request struct {
	method       string
	bucket       string
	path         string
	signpath     string
	params       url.Values
	headers      http.Header
	baseurl      string
	payload      io.Reader
	prepared     bool
	responsetype ResponseType
}

func (req *request) CreateHTTPRequest() (hreq *http.Request, err error) {
	u, err := req.url(false)
	if err != nil {
		return nil, err
	}

	hreq = &http.Request{
		URL:        u,
		Method:     req.method,
		ProtoMajor: 1,
		ProtoMinor: 1,
		Close:      true,
		Header:     req.headers,
	}

	if v, ok := req.headers["Content-Length"]; ok {
		hreq.ContentLength, _ = strconv.ParseInt(v[0], 10, 64)
		delete(req.headers, "Content-Length")
	}
	if req.payload != nil {
		// fmt.Println("body:", ioutil.NopCloser(req.payload))
		hreq.Body = ioutil.NopCloser(req.payload)
	}
	return
}

// URL returns a non-signed URL that allows retriving the
// object at path. It only works if the object is publicly
// readable (see SignedURL).
func (b *Bucket) URL(path string) string {
	req := &request{
		bucket: b.Name,
		path:   path,
	}
	err := b.SCS.prepare(req)
	if err != nil {
		panic(err)
	}
	u, err := req.url(true)
	if err != nil {
		panic(err)
	}
	u.RawQuery = ""
	return u.String()
}

// SignedURL returns a signed URL that allows anyone holding the URL
// to retrieve the object at path. The signature is valid until expires.
func (b *Bucket) SignedURL(path string, expires time.Time) string {
	req := &request{
		bucket: b.Name,
		path:   path,
		params: url.Values{"Expires": {strconv.FormatInt(expires.Unix(), 10)}},
	}
	err := b.SCS.prepare(req)
	if err != nil {
		panic(err)
	}
	u, err := req.url(true)
	if err != nil {
		panic(err)
	}
	return u.String()
}

// sohucsShouldEscape returns true if byte should be escaped
func sohucsShouldEscape(c byte) bool {
	// return !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
	// 	(c >= '0' && c <= '9') || c == '_' || c == '-' || c == '~' || c == '.' || c == '/' || c == ':')
	return !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') || c == '_' || c == '-' || c == '~' || c == '.' || c == '/')
	// || c == ':')
}

// sohucsEscape does uri escaping exactly as Sohucs does
func sohucsEscape(s string) string {
	hexCount := 0

	for i := 0; i < len(s); i++ {
		if sohucsShouldEscape(s[i]) {
			hexCount++
		}
	}

	if hexCount == 0 {
		return s
	}

	t := make([]byte, len(s)+2*hexCount)
	j := 0
	for i := 0; i < len(s); i++ {
		if c := s[i]; sohucsShouldEscape(c) {
			t[j] = '%'
			t[j+1] = "0123456789ABCDEF"[c>>4]
			t[j+2] = "0123456789ABCDEF"[c&15]
			j += 3
		} else {
			t[j] = s[i]
			j++
		}
	}
	return string(t)
}

func SohucsUnEscape(s string) string {
	hexCount := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '%' {
			hexCount++
			i = i + 2
		}
	}

	unEscape := func(c byte) byte {
		if c >= '0' && c <= '9' {
			return c - '0'
		}
		if c >= 'A' && c <= 'F' {
			return c - 'A' + 10
		}
		if c >= 'a' && c <= 'f' {
			return c - 'a' + 10
		}
		return 0
	}

	t := make([]byte, len(s)-2*hexCount)
	j := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '%' {
			t[j] = unEscape(s[i+1])<<4 + unEscape(s[i+2])
			i = i + 2
		} else {
			t[j] = s[i]
		}
		j++
	}
	return string(t)
}

func (req *request) url(full bool) (*url.URL, error) {
	u, err := url.Parse(req.baseurl)
	if err != nil {
		return nil, fmt.Errorf("bad SCS endpoint URL %q: %v", req.baseurl, err)
	}
	u.Opaque = sohucsEscape(req.path)
	if full {
		u.Opaque = "//" + u.Host + u.Opaque
	}
	u.RawQuery = req.params.Encode()
	if strings.HasSuffix(u.RawQuery, "=") {
		u.RawQuery = strings.TrimSuffix(u.RawQuery, "=")
	}
	return u, nil
}

func (scs *SCS) query(req *request, resp interface{}) error {
	err := scs.prepare(req)
	if err == nil {
		// set redirect function
		scs.HTTPClient = func() (client *http.Client) {
			client = http.DefaultClient
			client.Transport = http.DefaultTransport
			/*
			   client.Transport.(*http.Transport).Dial = func(network, addr string) (net.Conn, error) {
			       fmt.Println("!!!!newwork =", network, ", addr =", addr)
			       return net.Dial(network, addr)
			   }
			*/
			// client.Transport.(*http.Transport).DisableCompression = true
			client.CheckRedirect = func(request *http.Request, via []*http.Request) error {
				return scs.redirectProc(request, via, req)
			}
			return
		}
		// run
		var httpResponse *http.Response
		httpResponse, err = scs.run(req, resp)
		if resp == nil && httpResponse != nil {
			httpResponse.Body.Close()
		}
	}
	return err
}

func (scs *SCS) prepare(req *request) error {
	if !req.prepared {
		req.prepared = true
		if req.method == "" {
			req.method = "GET"
		}

		params := make(url.Values)
		headers := make(http.Header)
		for k, v := range req.params {
			params[k] = v
		}
		for k, v := range req.headers {
			headers[k] = v
		}
		req.params = params
		req.headers = headers
		if !strings.HasPrefix(req.path, "/") {
			req.path = "/" + req.path
		}
		req.signpath = req.path

		if req.bucket != "" {
			req.baseurl = scs.Region.SCSBucketEndpoint
			if req.baseurl == "" {
				// Use the path method to address the bucket.
				req.baseurl = scs.Region.SCSEndpoint
				req.path = "/" + req.bucket + req.path
			} else {
				// Just in case, prevent injection.
				if strings.IndexAny(req.bucket, "/:@") >= 0 {
					return fmt.Errorf("bad SCS bucket: %q", req.bucket)
				}
				req.baseurl = strings.Replace(req.baseurl, "${bucket}", req.bucket, -1)
			}
			req.signpath = "/" + req.bucket + req.signpath
		} else {
			req.baseurl = scs.Region.SCSEndpoint
		}
	}

	// Always sign again as it's not clear how far the
	// server has handled a previous attempt.
	u, err := url.Parse(req.baseurl)
	if err != nil {
		return fmt.Errorf("bad SCS endpoint URL %q: %v", req.baseurl, err)
	}
	req.headers["Host"] = []string{u.Host}
	req.headers["Date"] = []string{time.Now().In(time.UTC).Format(time.RFC1123)}

	// signature
	if !strings.HasSuffix(req.signpath, "/") &&
		len(sohucs.IAM.SCSEndpoint) > len("http://") &&
		u.Host == sohucs.IAM.SCSEndpoint[len("http://"):] {
		req.signpath += "/"
	}
	sign(scs.Auth, req.method, sohucsEscape(req.signpath), req.params, req.headers)
	return nil
}

func (scs *SCS) run(req *request, resp interface{}) (*http.Response, error) {
	if debug {
		log.Printf("Running SCS request: %#v", req)
	}
	hreq, err := req.CreateHTTPRequest()
	if err != nil {
		return nil, err
	}
	if debug {
		log.Println("========Request========")
		log.Println("URL =", hreq.URL)
		log.Println("URL.Path =", hreq.URL.Path)
		log.Println(httpRequestDescriptor(*hreq))
		log.Println("========Request Standard format========")
		/*
		   out, _ := httputil.DumpRequestOut(hreq, true)
		   // log.Println(strings.Replace(string(out), "\r", "", -1))
		   os.Stdout.Write(out)
		*/
		log.Println("=======END======")
		log.Println("httpreqeust=", hreq)
		log.Println("scs=", scs)
	}

	hresp, err := scs.HTTPClient().Do(hreq)
	if err != nil {
		return nil, err
	}

	/*
	   bodyCopy := bytes.NewBufferString("")
	   hresp.Body  = ioutil.NopCloser(io.TeeReader(hresp.Body, bodyCopy))
	*/
	if debug {
		log.Println("=======return data========")
		if isPrintBody {
			dump, _ := httputil.DumpResponse(hresp, true)
			log.Printf("} -> %s\n", dump)
			fmt.Println("RESPONSE\n", string(dump))
		}

		log.Println("==== PRINT HEADER")
		log.Println(hresp.Header)
		log.Println("==== PRINT BODY")
		// log.Println(hresp.Body)
		log.Println("=======return data end========")
		log.Println("err=", err)
		log.Println("status code =", hresp.StatusCode)
		log.Println("resp =", resp)
	}

	fmt.Println("hresp.StatusCode:", hresp.StatusCode)
	// redirect
	if hresp.StatusCode >= 300 && hresp.StatusCode < 400 {
		// defer hresp.Body.Close()
		new_request, err := scs.redirectProc2(req, hresp)
		fmt.Println("redirectProc2 err:", err)
		if err != nil {
			return nil, err
		}
		return scs.run(new_request, resp)
	}

	if hresp.StatusCode != 200 && hresp.StatusCode != 204 && hresp.StatusCode != 206 {
		defer hresp.Body.Close()
		return nil, buildError(hresp)
	}
	if resp != nil {
		switch req.responsetype {
		case kXmlBody:
			if hresp.Body != nil {
				/*
				   // fmt.Println("resp =", resp)
				   // fmt.Println("req.responsetype =", req.responsetype)
				   body := make([]byte, 1024000)
				   var n int
				   n, err = hresp.Body.Read(body)
				   fmt.Printf("read n = %v\n", n)
				   fmt.Printf("!!!!![XML]%s[Done]\n", string(body)) // [0:len(body)-1]))
				   err = xml.NewDecoder(bytes.NewBufferString(string(body))).Decode(resp)
				   fmt.Printf("resp =%v\n", resp)
				   fmt.Printf("err =%v\n", err)
				*/
				err = xml.NewDecoder(hresp.Body).Decode(resp)
			}
			// fmt.Println("!!!!![XML]err =", err)
			defer hresp.Body.Close()
		case kJsonBody:
			if hresp.Body != nil {
				err = json.NewDecoder(hresp.Body).Decode(resp)
			}
			defer hresp.Body.Close()
		case kMetaHeader:
			err = GetMetaHeaderContent(hresp, resp)
			defer hresp.Body.Close()
		case kHeaderAndJsonBody:
			headResp, ok := resp.(ResponseWithHeader)
			if !ok {
				return nil, errors.New("response set kHeaderAndJsonBody mark" +
					", but provide a pointer not implemented ResponseWithHeader" +
					" interface")
			}
			defer hresp.Body.Close()
			GetHeaderContent(hresp, headResp)
			err = json.NewDecoder(hresp.Body).Decode(resp)
		case kFunc:
			err = resp.(ResponseFunc)(hresp)
			defer hresp.Body.Close()
		case kIgnoreResponse:
		default:
			err = errors.New("unknow required return type")
		}
	}
	/*
		    if err != nil {
		        // dump, _ := httputil.DumpResponse(hresp, true)
				// log.Printf("!!!!!body =\n", bodyCopy)

		    }
	*/
	return hresp, err
}

// Error represents an error in an operation with SCS.
type Error struct {
	StatusCode int    // HTTP status code (200, 403, ...)
	Code       string //
	Message    string // The human-oriented error message
	BucketName string
	RequestId  string
	HostId     string
}

func (e *Error) Error() string {
	return e.Message
}

func buildError(r *http.Response) error {
	if debug {
		log.Printf("got error (status code %v)", r.StatusCode)
		data, err := ioutil.ReadAll(r.Body)
		if err != nil {
			log.Printf("\tread error: %v", err)
		} else {
			log.Printf("\tdata:\n%s\n\n", data)
		}
		r.Body = ioutil.NopCloser(bytes.NewBuffer(data))
	}

	err := Error{}
	// TODO return error if Unmarshal fails?
	xml.NewDecoder(r.Body).Decode(&err)
	r.Body.Close()
	err.StatusCode = r.StatusCode
	if err.Message == "" {
		err.Message = r.Status
	}
	if debug {
		log.Printf("err: %#v\n", err)
	}
	return &err
}

func shouldRetry(err error) bool {
	if err == nil {
		return false
	}
	switch err {
	case io.ErrUnexpectedEOF, io.EOF:
		return true
	}
	switch e := err.(type) {
	case *net.DNSError:
		return true
	case *net.OpError:
		switch e.Op {
		case "read", "write":
			return true
		}
	case *Error:
		switch e.Code {
		case "InternalError", "NoSuchUpload", "NoSuchBucket":
			return true
		}
	}
	return false
}

func hasCode(err error, code string) bool {
	scserr, ok := err.(*Error)
	return ok && scserr.Code == code
}

// add 2015-01-23
type httpRequestDescriptor http.Request

func (req httpRequestDescriptor) String() string {
	return fmt.Sprintln("Method=", req.Method) +
		fmt.Sprintln("URL=", req.URL) +
		fmt.Sprintln("Proto=", req.Proto) +
		fmt.Sprintln("ProtoMajor=", req.ProtoMajor) +
		fmt.Sprintln("ProtoMinor=", req.ProtoMinor) +
		fmt.Sprintln("Header=", req.Header) +
		fmt.Sprintln("Body=", req.Body) +
		fmt.Sprintln("ContentLength=", req.ContentLength) +
		fmt.Sprintln("TransferEncoding=", req.TransferEncoding) +
		fmt.Sprintln("Close=", req.Close) +
		fmt.Sprintln("Host=", req.Host) +
		fmt.Sprintln("Form=", req.Form) +
		fmt.Sprintln("PostForm=", req.PostForm) +
		fmt.Sprintln("MultipartForm=", req.MultipartForm) +
		fmt.Sprintln("Trailer=", req.Trailer) +
		fmt.Sprintln("RemoteAddr=", req.RemoteAddr) +
		fmt.Sprintln("RequestURI=", req.RequestURI)
	// fmt.Sprintln("TLS=", *req.TLS);
}

// meta data related functions
type GetMetaResp map[string]string

func (bucket *Bucket) GetMeta(object string) (result *GetMetaResp, err error) {
	// prepare
	req := &request{
		bucket:       bucket.Name,
		method:       "HEAD",
		path:         object,
		responsetype: kMetaHeader,
	}
	req.headers = make(http.Header)
	req.headers.Add("x-scs-version-id", "")
	req.params = make(url.Values)

	// query
	result = &GetMetaResp{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = bucket.SCS.query(req, map[string]string(*result))
		if !shouldRetry(err) {
			if debug {
				log.Println("err=", err)
			}
			break
		}
	}

	// return
	if err != nil {
		return nil, err
	}
	return result, nil
}

type SetMetaResp map[string]string

func (bucket *Bucket) SetMeta(object string, keyvalues map[string]string) (result *SetMetaResp, err error) {
	// prepare
	req := &request{
		bucket:       bucket.Name,
		method:       "PUT",
		path:         object,
		responsetype: kIgnoreResponse,
	}
	req.headers = make(http.Header)
	req.headers.Add("x-scs-version-id", "")
	req.params = make(url.Values)
	req.params.Add("metadata", "")
	reqbody := utils.FormatMetaInfo(keyvalues)
	req.payload = ioutil.NopCloser(strings.NewReader(
		reqbody))
	if debug {
		log.Println("request body=", reqbody)
	}

	// query
	result = &SetMetaResp{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = bucket.SCS.query(req, result)
		if !shouldRetry(err) {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}

func GetHeaderContent(httpResponse *http.Response, response ResponseWithHeader) {
	if response == nil {
		return
	}

	respHeader := response.GetHeader()

	for key, values := range map[string][]string(httpResponse.Header) {
		str_tmp := ""
		for _, value := range values {
			str_tmp = str_tmp + value
		}
		respHeader[strings.ToLower(key)] = str_tmp
	}
	return
}
func GetMetaHeaderContent(httpResponse *http.Response, response interface{}) (err error) {

	if response == nil {
		return nil
	}

	resp, ok := response.(map[string]string)
	if !ok {
		return errors.New("input paramater type error")
	}

	for key, values := range map[string][]string(httpResponse.Header) {
		// check
		if !utils.IsMatchMetaInfoFormat(key) {
			continue
		}

		str_tmp := ""
		for _, value := range values {
			str_tmp = str_tmp + value
		}
		resp[key] = str_tmp
	}
	return nil
}

func (scs SCS) redirectProc(hreq *http.Request, via []*http.Request, originRequest *request) (err error) {
	// modify request
	if debug {
		fmt.Println("=========REDIRECT========")
		fmt.Println("url =", hreq.URL)
		fmt.Println("new host =", hreq.URL.Host)
	}
	scs.Region = sohucs.Region{"tmp", hreq.URL.Scheme + "://" + hreq.URL.Host, ""}

	// scs.Region = sohucs.Regions[strings.TrimSuffix(hreq.URL.Host, ".scs.sohucs.com")]
	if originRequest.bucket != "" {
		//  && strings.HasSuffix(originRequest.baseurl, ".scs.sohucs.com") {
		originRequest.path = originRequest.path[strings.IndexAny(originRequest.path[1:], "/")+1:]
	}

	// remake request
	originRequest.prepared = false
	originRequest.headers.Del("Authorization")
	err = scs.prepare(originRequest)
	if err != nil {
		return
	}
	hreq_tmp, err := originRequest.CreateHTTPRequest()
	*hreq = *hreq_tmp
	if err != nil {
		return
	}

	// print if debug
	if debug {
		fmt.Println(httpRequestDescriptor(*hreq))
		fmt.Println("== == ==")
		out, _ := httputil.DumpRequestOut(hreq, true)
		fmt.Println(strings.Replace(string(out), "\r", "", -1))
		fmt.Println("========END REDIRECT========")

	}
	return nil
}

func (scs *SCS) redirectProc2(req *request, hresp *http.Response) (new_req *request, err error) {
	switch hresp.StatusCode {
	case 307:
		// get new location
		locations, ok := hresp.Header["Location"]
		if !ok || len(locations) == 0 {
			return nil, errors.New("redirect, but could not find new location")
		}
		location_url, err := url.Parse(locations[0])

		// reset location
		new_req = req
		req.payload = bytes.NewReader(scs.tmp_body)
		req.headers.Add("Content-Length", strconv.FormatInt(int64(len(scs.tmp_body)), 10))
		scs.Region = sohucs.Region{"tmp", location_url.Scheme + "://" + location_url.Host, ""}

		if new_req.bucket != "" {
			new_req.path = new_req.path[strings.IndexAny(new_req.path[1:], "/")+1:]
		}

		// remake request
		new_req.prepared = false
		new_req.headers.Del("Authorization")
		err = scs.prepare(new_req)
		if err != nil {
			return nil, err
		}
		return new_req, nil
	default:
		return nil, errors.New("unknow redirect")
	}

}

type makeBucketConfig struct {
	XMLName xml.Name `xml:"CreateBucketConfiguration"`
	Region  string   `xml:"LocationConstraint"`
}

func (scs *SCS) MkBucket(bucketName string) (err error) {
	// create request
	req := &request{
		bucket: bucketName,
		method: "PUT",
	}
	bucketConfig := makeBucketConfig{
		Region: scs.Region.SCSEndpoint[len("http://"):],
	}
	innerBuffer := []byte{}
	buffer := bytes.NewBuffer(innerBuffer)
	err = xml.NewEncoder(buffer).Encode(&bucketConfig)
	if err != nil {
		return
	}
	scs.tmp_body = buffer.Bytes()

	req.headers = make(http.Header)
	req.headers.Add("Content-Length", strconv.FormatInt(int64(len(scs.tmp_body)), 10))

	// query
	var oldRegion sohucs.Region = scs.Region
	// scs.Region = sohucs.BJCTC
	scs.Region = sohucs.BJCNC
	for attempt := attempts.Start(); attempt.Next(); {
		req.headers = make(http.Header)
		req.headers.Add("Content-Length", strconv.FormatInt(int64(len(scs.tmp_body)), 10))
		req.payload = bytes.NewReader(scs.tmp_body)
		err = scs.query(req, nil)
		if !shouldRetry(err) {
			break
		}
	}
	scs.Region = oldRegion
	return
}

/*
this is old cdn fresh struct

	type FreshCDNBody struct {
		XMLName		xml.Name	`xml:"Invalidation"`
		Files		[]freshFile	`xml:"FileUrls"`
		Dirs		[]freshDir	`xml:"DirUrls"`
	}

	type freshFile struct {
		FileUrl		string
	}

	type freshDir struct {
		DirUrl		string
	}

	type FreshCDNResponse struct {
		XMLName			xml.Name	`xml:"InvalidationID"`
		InvalidationID	string		`xml:"InvalidationID"`
	}

	type FreshResult struct {
		XMLName		xml.Name			`xml:"InvalidationList"`
		Items		[]invalidationItem	`xml:"InvalidationItem"`
	}

	type invalidationItem struct {
		Path		string
		Status		string
	}
*/
type ResponseWithHeader interface {
	GetHeader() map[string]string
}
type FreshCDNBody struct {
	InternalID string   `json:"internalId"`
	Files      []string `json:"files"`
	Dirs       []string `json:"dirs"`
	Domain     string   `json:"domain"`
}

type FreshCDNResponse struct {
	Header   map[string]string
	HasError bool `json:"hasError"`
}

func (resp *FreshCDNResponse) GetHeader() map[string]string {
	return resp.Header
}

type FreshQueryResult struct {
	Items []FreshStatus `json:"purge_items"`
}
type FreshStatus struct {
	RequestID string `json:"request_id"`
	Path      string `json:"path"`
	Status    string `json:"status"`
	Time      string `json:"time"`
}

func (scs *SCS) FreshCDN(distributionID string, scsurl sohucs.SCSURL) (queryID string, err error) {
	// create request
	freshBody := FreshCDNBody{}
	freshBody.Dirs = []string{}
	freshBody.Files = []string{}
	if scsurl.IsDir {
		freshBody.Dirs = append(freshBody.Dirs, scsurl.Path())
	} else {
		freshBody.Files = append(freshBody.Files, scsurl.Path())
	}
	freshBody.InternalID = distributionID
	originBuffer := []byte{}
	buffer := bytes.NewBuffer(originBuffer)
	err = json.NewEncoder(buffer).Encode(&freshBody)
	if err != nil {
		return
	}

	//
	headers := map[string][]string{
		"Content-Type":   {"application/x-www-form-urlencoded"},
		"Content-Length": {strconv.FormatInt(int64(buffer.Len()), 10)},
		"X-Request-With": {"XMLHttpRequest"},
	}

	req := &request{
		method:       "PUT",
		headers:      headers,
		path:         "/cdn/purge",
		payload:      buffer,
		responsetype: kHeaderAndJsonBody,
	}

	// query
	response := &FreshCDNResponse{
		Header: make(map[string]string),
	}
	for attempt := attempts.Start(); attempt.Next(); {
		err = scs.query(req, response)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		// fmt.Println("!!!RETURN")
		// fmt.Println("response =", response)
		if err != nil {
			return "", err
		}
		if response.HasError {
			return "", errors.New("a inner error occur")
		}
		// fmt.Println("!!!header = ", response.Header)
		queryID, ok := response.Header["x_cnc_requestid"]
		if !ok {
			return "", errors.New("fresh cdn failed")
		}
		return queryID, nil
	}
	return
}

func (scs *SCS) QueryFreshCDNResult(distributionID string, requestID string) (status map[string]string, err error) {
	err = nil

	// prepare data
	headers := map[string][]string{
		"X-Request-With": {"XMLHttpRequest"},
	}
	UsrInfo, err := scs.GetUserInfo()
	if err != nil {
		return
	}

	params := map[string][]string{
		"account_id":  {UsrInfo.Name},
		"internal_id": {distributionID},
	}
	req := &request{
		method:       "GET",
		headers:      headers,
		params:       params,
		path:         "/cdn/purge",
		responsetype: kJsonBody,
	}

	// query
	response := &FreshQueryResult{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = scs.query(req, response)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		if err != nil {
			return nil, err
		}
		status = make(map[string]string)
		for _, item := range response.Items {
			if requestID == "" || item.RequestID == requestID {
				status[item.Path] = item.Status
			}
		}
		return
	}
	return nil, errors.New("query fresh status failed, retry exceed max number")
}

/*
	type BucketInfo struct {
		Data			BucketData		`json:"bucketName"`
		ErrorCode		string			`json:"errorCode"`
		ErrorMsg		string			`json:"errorMsg"`
		HasError		bool			`json:"hasError"`
	}

	type BucketData struct {
	    BucketName      string          `json:"bucketName"`
	    CreateTime      string          `json:"createTime"`
	    Location        string          `json:"location"`
	    MirrorStorage   mirrorStorage   `json:"mirrorStorage"`
		Owner           string          `json:"owner"`
		Permission		string			`json:"permission"`
		VerState		bool			`json:"verState"`
	}

	type mirrorStorage struct {
		Host			string			`json:"host"`
		List			string			`json:"list"`
		Store			string			`json:"store"`
	}

	func (bucket *Bucket) GetBucketInfo() (response *BucketInfo, err error) {
	    // create data

//    param := map[string][]string {
//        "bucketName"  : {bucket.Name},
//        "authId"      : {"anonymous_" + bucket.Name + "_default"},
//    }
//    headers := map[string][]string {
//        "Content-Type"  : {""}, //{"application/x-www-form-urlencoded"},
//    }
//

	    // query
	    req := &request{
	        method  : "GET",
	        // path    : "/GetBucketInfoServlet",
	        params  : map[string][]string {"policy" : {""}},
	        bucket  : bucket.Name,
	        // headers : headers,
	    }
	    // response = &BucketInfo {}
	    for attempt := attempts.Start(); attempt.Next(); {
	        err = bucket.SCS.query(req, nil)
	        if shouldRetry(err) && attempt.HasNext() {
	            continue
	        }
			return
	    }
		return
	}
*/
type BucketAuthorityResponse interface {
	ParseBucketAuthorityResponse(io.Reader) (ok bool)
}
type BucketEnableAuthorityResponse struct {
	Version   string
	Statement []EnableAuthorityStatement
}
type BucketDisableAuthorityResponse struct {
	Version   string
	Statement []DisableAuthorityStatement
}

func (resp *BucketEnableAuthorityResponse) ParseBucketAuthorityResponse(
	body io.Reader) bool {
	// fmt.Println("!!!body =", body)
	json.NewDecoder(body).Decode(resp)
	// fmt.Println("!!!authorityResponse =", resp)
	if len(resp.Statement) == 0 {
		return false
	}
	for _, statement := range resp.Statement {
		if len(statement.Action) == 0 && statement.Principal == "" {
			return false
		}
	}
	return true
}

func (resp *BucketDisableAuthorityResponse) ParseBucketAuthorityResponse(
	body io.Reader) bool {
	// fmt.Println("!!!body =", body)
	json.NewDecoder(body).Decode(resp)
	// fmt.Println("!!!authorityResponse =", resp)
	if len(resp.Statement) == 0 {
		return false
	}
	emptyStruct := PrincipalStruct{}
	for _, statement := range resp.Statement {
		if statement.Action == "" && statement.Principal == emptyStruct {
			return false
		}
	}
	return true
}

type EnableAuthorityStatement struct {
	Effect    string
	Action    []string `json:"Action"`
	Principal string   `json:"Principal"`
	Resource  []string
}
type DisableAuthorityStatement struct {
	Effect    string
	Action    string          `json:"Action"`
	Principal PrincipalStruct `json:"Principal"`
	Resource  []string
}
type PrincipalStruct struct {
	SOHUCS string
}

func ParseBucketAuthorityResponse(hrep *http.Response) (
	rep BucketAuthorityResponse, err error) {
	// var buffer, bufferCopy []byte
	// var n int
	// n, err = hrep.Body.Read(buffer)
	// if err != nil {
	//     return
	// }
	// copy(bufferCopy, buffer)
	// fmt.Println("!!!!read num =", n)

	buffer := bytes.NewBuffer([]byte{})
	rep = &BucketEnableAuthorityResponse{}
	ok := rep.ParseBucketAuthorityResponse(io.TeeReader(hrep.Body, buffer))
	if ok {
		return
	}

	rep = &BucketDisableAuthorityResponse{}
	ok = rep.ParseBucketAuthorityResponse(buffer)
	if ok {
		return
	}

	return nil, errors.New("could not parse the http response body")
}

/*
	func NewBucketAuthorityResponse() (*BucketAuthorityResponse) {
	    return & BucketAuthorityResponse {
	        Version     :   "",
	        Statement   :   make([]AuthorityStatement, 0),
	    }
	}

	func NewAuthorityStatement() (* AuthorityStatement) {
	    return & AuthorityStatement {
	        Action      :   []string{},
	        Resource    :   []string{},
	    }
	}
*/
func (bucket *Bucket) GetAuthority() (response string, err error) {
	// return authority is read or unread

	// query
	req := &request{
		method:       "GET",
		params:       map[string][]string{"policy": {""}},
		bucket:       bucket.Name,
		responsetype: kFunc,
	}
	// resp := &BucketAuthorityResponse{}
	var resp BucketAuthorityResponse
	respFunc := ResponseFunc(func(hrep *http.Response) (err error) {
		resp, err = ParseBucketAuthorityResponse(hrep)
		return
	})
	for attempt := attempts.Start(); attempt.Next(); {
		err = bucket.SCS.query(req, respFunc)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}

		// judge for weaher the bucket is readable for everyone
		if err != nil {
			return
		}
		switch resp.(type) {
		case *BucketEnableAuthorityResponse:
			return "read", nil
		case *BucketDisableAuthorityResponse:
			return "unread", nil
		default:
			return "", errors.New("unknow type message return")
		}
	}
	return
}

type SetAuthorityResponse struct {
	Data      setAuthorityData `json:"data"`
	ErrorCode string           `json:"errorCode"`
	ErrorMsg  string           `json:"errorMsg"`
	HasError  bool             `json:"hasError"`
}
type setAuthorityData struct {
	Flag bool `json:"flag"`
}

func (bucket *Bucket) SetAuthority(enable bool) (err error) {
	// create data
	// body    := "bucketName=" + bucket.Name + "&authId=" +
	//             "anonymous_" + bucket.Name + "_default"
	EnableBody := "{\"Version\": \"2014-03-26\",\"Statement\":[{\"Effect\": \"Allow\",\"Action\": [\"scs:listObjects\",\"scs:listVersions\",\"scs:listMultipartUploads\",\"scs:listParts\",\"scs:getObject\",\"scs:getObjectMetadata\"],\"Principal\": \"*\",\"Resource\": [\"srn:sohucs:scs:::$BUCKET_NAME$/*\",\"srn:sohucs:scs:::$BUCKET_NAME$\"]}]}"
	DisableBody := "{\"Version\":\"2014-03-26\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"*\",\"Principal\":{\"SOHUCS\":\"$BUCKET_OWNER_SRN$\"},\"Resource\":[\"srn:sohucs:scs:::$BUCKET_NAME$/*\",\"srn:sohucs:scs:::$BUCKET_NAME$\"]}]}"

	headers := map[string][]string{
		"Content-Type": {"application/x-www-form-urlencoded"},
	}
	// var path string
	var body string
	if enable {
		// path = "EnableBucketAnonymousReadServlet"
		body = strings.Replace(EnableBody, "$BUCKET_NAME$", bucket.Name, -1)
	} else {
		// path = "DisableBucketAnonymousReadServlet"
		body = strings.Replace(DisableBody, "$BUCKET_NAME$", bucket.Name, -1)
		// fmt.Println("request body =", body)
		usrInfo, err := bucket.SCS.GetUserInfo()
		if err != nil {
			return err
		}
		body = strings.Replace(body, "$BUCKET_OWNER_SRN$", usrInfo.Name, -1)
		// fmt.Println("request body =", body)
	}
	if debug {
		fmt.Println("request body =", body)
	}

	// query
	req := &request{
		method: "PUT",
		// path    : "SCS",
		params:       map[string][]string{"policy": {""}},
		headers:      headers,
		responsetype: kJsonBody,
		payload:      bytes.NewBufferString(body),
		bucket:       bucket.Name,
	}
	// response := &SetAuthorityResponse {}
	for attempt := attempts.Start(); attempt.Next(); {
		err = bucket.SCS.query(req, nil)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		/*
			if response.HasError {
				return errors.New("a inner error occur on service")
			}
			if response.ErrorCode != "" {
				return errors.New("return error(" + response.ErrorCode + ") : " + response.ErrorMsg)
			}
			if !response.Data.Flag {
				return errors.New("set authority error")
			}
		*/
		return
	}
	return

}

type UsrInfo struct {
	Account    xml.Name `xml:"Account"`
	Name       string
	Password   string
	CreateTime string
	Mail       string
	Salt       string
	Phone      string
	Status     string
}

func (scs *SCS) GetUserInfo() (usrInfo *UsrInfo, err error) {
	originRegion := scs.Region
	scs.Region = sohucs.IAM
	req := &request{
		method: "GET",
		path:   "/account",
	}
	usrInfo = &UsrInfo{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = scs.query(req, usrInfo)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		scs.Region = originRegion
		return
	}
	scs.Region = originRegion
	return
}

type ListDistributionResponse struct {
	HasError bool           `json:"hasError"`
	Data     []Distribution `json:"data"`
}

func (list ListDistributionResponse) String() (str string) {
	str = "HasError : " + strconv.FormatBool(list.HasError) + "\nData : [\n"
	for _, distribution := range list.Data {
		str += distribution.String()
	}
	str += "\n]"
	return
}

type Distribution struct {
	AccountId  string `json:"account_id"`
	Cname      string `json:"cname"`
	DomainName string `json:"domain_name"`
	InternalId string `json:"internal_id"`
	Enable     bool   `json:"enabled"`
}

func (distribution Distribution) String() string {
	return "AccountId : " + distribution.AccountId + ", Cname : " + distribution.Cname + ", DomainName : " + distribution.DomainName + ", InternalId : " + distribution.InternalId + ", Enable : " + strconv.FormatBool(distribution.Enable)
}

func (scs *SCS) GetDistributionList() (distribution_list []Distribution, err error) {
	UsrInfo, err := scs.GetUserInfo()
	if err != nil {
		return nil, err
	}

	params := map[string][]string{
		"view":      {"brief"},
		"accountId": {UsrInfo.Name},
		// "_"             :   {strconv.FormatInt(time.Now().Unix(), 10)},
	}
	/*
	   headers := map[string][]string {
	       "X-Requested-With"  : {"XMLHttpRequest"},
	   }
	*/

	req := &request{
		method: "GET",
		// headers :   headers,
		path:         "cdn/distribution",
		params:       params,
		responsetype: kJsonBody,
	}

	response := &ListDistributionResponse{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = scs.query(req, response)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		if err != nil {
			return nil, err
		}
		if response.HasError {
			return response.Data, errors.New("server return internal error")
		} else {
			return response.Data, nil
		}
	}
	return nil, errors.New("query server failed")
}

func (scs *SCS) GetDistributionFromCName(cname string) (Distribution, error) {
	distribution_list, err := scs.GetDistributionList()
	if err != nil {
		return Distribution{}, err
	}

	for _, distribution := range distribution_list {
		if distribution.Cname != cname {
			continue
		}
		if distribution.Enable {
			return distribution, nil
		} else {
			return distribution, errors.New("this distribution " + cname + " is disabled")
		}
	}
	return Distribution{}, errors.New("no distribution " + cname + " is existed")
}

func (scs *SCS) QueryFreshCDNAllResult(distributionID string) (status []FreshStatus, err error) {
	err = nil

	// prepare data
	headers := map[string][]string{
		"X-Request-With": {"XMLHttpRequest"},
	}
	UsrInfo, err := scs.GetUserInfo()
	if err != nil {
		return
	}

	params := map[string][]string{
		"account_id":  {UsrInfo.Name},
		"internal_id": {distributionID},
	}
	req := &request{
		method:       "GET",
		headers:      headers,
		params:       params,
		path:         "/cdn/purge",
		responsetype: kJsonBody,
	}

	// query
	response := &FreshQueryResult{}
	for attempt := attempts.Start(); attempt.Next(); {
		err = scs.query(req, response)
		if shouldRetry(err) && attempt.HasNext() {
			continue
		}
		if err != nil {
			return nil, err
		}
		if debug {
			fmt.Println("[DEBUG] Items len =", len(response.Items))
			for _, item := range response.Items {
				fmt.Println("[DEBUG]", item)
			}
		}
		return response.Items, nil
	}
	return nil, errors.New("query status failed, exceed max retry number")
}

func (scs *SCS) QueryFreshCDNResultFromCDNPath(cpath sohucs.CDNPath) (status FreshStatus, err error) {
	distribution, err := scs.GetDistributionFromCName(cpath.CName)
	if err != nil {
		return FreshStatus{}, err
	}
	if debug {
		fmt.Println("[DEBUG] distribution:", distribution)
	}

	status_list, err := scs.QueryFreshCDNAllResult(distribution.InternalId)
	if err != nil {
		return FreshStatus{}, err
	}

	for _, status := range status_list {
		if debug {
			fmt.Println("[DEBUG] status:", status)
		}

		status_cpath, err := sohucs.ParseCDNPath(status.Path)
		if err != nil {
			continue
		}
		if !sohucs.IsSameWithoutProtocol(status_cpath, cpath) {
			continue
		}
		return status, nil
	}

	return FreshStatus{}, errors.New("no " + cpath.String() + " find")
}

func (scs *SCS) FreshCDNAccordingToCDNPath(cpath sohucs.CDNPath) (distribution Distribution, query_id string, err error) {
	distribution, err = scs.GetDistributionFromCName(cpath.CName)
	if err != nil {
		return Distribution{}, "", err
	}

	query_id, err = scs.FreshCDN(distribution.InternalId, cpath.ToSCSURL())
	return
}
