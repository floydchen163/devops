package common

import (
	"context"
	"crypto/aes"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"github.com/viki-org/dnscache"
	"go.uber.org/zap/buffer"
	"io"
	"io/ioutil"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

func SuccessData(data interface{}) Resp {
	return Resp{
		Data:    data,
		Code:    0,
		Success: true,
	}
}

func DefaultFail(msg string) Resp {
	return FailsInfo(1000000, msg)
}

func FailsInfo(code int, msg string) Resp {
	return Resp{
		Code:    code,
		Msg:     msg,
		Success: false,
	}
}

func AuthorizationHeader(user, password string) string {
	base := user + ":" + password
	return "Basic " + base64.StdEncoding.EncodeToString(StringToBytes(base))
}

func StringToBytes(s string) []byte {
	return *(*[]byte)(unsafe.Pointer(
		&struct {
			string
			Cap int
		}{s, len(s)},
	))
}

func BytesToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

func AESEncrypt(src []byte, key []byte) (encrypted []byte, error error) {
	cipher, err := aes.NewCipher(generateKey(key))
	if err != nil {
		return nil, err
	}
	length := (len(src) + aes.BlockSize) / aes.BlockSize
	plain := make([]byte, length*aes.BlockSize)
	copy(plain, src)
	pad := byte(len(plain) - len(src))
	for i := len(src); i < len(plain); i++ {
		plain[i] = pad
	}
	encrypted = make([]byte, len(plain))
	for bs, be := 0, cipher.BlockSize(); bs <= len(src); bs, be = bs+cipher.BlockSize(), be+cipher.BlockSize() {
		cipher.Encrypt(encrypted[bs:be], plain[bs:be])
	}

	return encrypted, nil
}

func AESDecrypt(encrypted []byte, key []byte) (decrypted []byte, err error) {
	cipher, err := aes.NewCipher(generateKey(key))
	if err != nil {
		return nil, err
	}
	decrypted = make([]byte, len(encrypted))
	//
	for bs, be := 0, cipher.BlockSize(); bs < len(encrypted); bs, be = bs+cipher.BlockSize(), be+cipher.BlockSize() {
		cipher.Decrypt(decrypted[bs:be], encrypted[bs:be])
	}

	trim := 0
	if len(decrypted) > 0 {
		trim = len(decrypted) - int(decrypted[len(decrypted)-1])
	}

	return decrypted[:trim], nil
}

func generateKey(key []byte) (genKey []byte) {
	genKey = make([]byte, 16)
	copy(genKey, key)
	for i := 16; i < len(key); {
		for j := 0; j < 16 && i < len(key); j, i = j+1, i+1 {
			genKey[j] ^= key[i]
		}
	}
	return genKey
}

type RequestInfo interface {
	GetUrl() string
	GetMethod() HttpMethod
	GetHeader() map[string]string
	IsRaw() bool
	DoRequest() ([]byte, error)
	DoRequestWithCode() (int, error)
}

type DefaultRequestInfo struct {
	Client  *http.Client
	Url     string
	Method  HttpMethod
	Data    map[string]string
	Headers map[string]string
}

func (r *DefaultRequestInfo) IsRaw() bool {
	return false
}

type HttpMethod string

const (
	GET    HttpMethod = "GET"
	POST   HttpMethod = "POST"
	PUT    HttpMethod = "PUT"
	PATCH  HttpMethod = "PATCH"
	DELETE HttpMethod = "DELETE"
)

var (
	MethodMap = map[HttpMethod]string{
		GET:    "GET",
		POST:   "POST",
		PATCH:  "PATCH",
		PUT:    "PUT",
		DELETE: "DELETE",
	}

	httpClient *http.Client
	tlsClient  *http.Client
	tlsLock    sync.Mutex
	lock       sync.Mutex
	dnsCache   = dnscache.New(time.Minute * 5)
)

func GetTlsHttpClientInstance() *http.Client {
	if tlsClient != nil {
		return tlsClient
	}

	tlsLock.Lock()
	defer tlsLock.Unlock()
	if tlsClient != nil {
		return tlsClient
	}
	newDial := func(ctx context.Context, network, address string) (net.Conn, error) {
		separator := strings.LastIndex(address, ":")
		ip, err := dnsCache.FetchOneString(address[:separator])
		if err != nil {
			fmt.Println(fmt.Sprintf("parse address:%s--cause error:%s", address, err.Error()))
			return net.Dial(network, address)
		}
		return net.Dial(network, ip+address[separator:])
	}

	resolver := &net.Resolver{
		PreferGo: true,
		Dial:     newDial,
	}

	caCert, _ := ioutil.ReadFile("./certs/harbor-ca.crt")
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)
	cliCert, _ := tls.LoadX509KeyPair("./certs/harbor.crt", "./certs/harbor.key")
	config := &tls.Config{
		Certificates:       []tls.Certificate{cliCert},
		RootCAs:            caCertPool,
		InsecureSkipVerify: true,
	}

	tr := &http.Transport{
		Proxy:           http.ProxyFromEnvironment,
		TLSClientConfig: config,
		DialContext: (&net.Dialer{
			//Timeout:   30 * time.Second,
			KeepAlive: 40 * time.Second,
			Resolver:  resolver,
		}).DialContext,
		MaxIdleConns:        50,
		IdleConnTimeout:     60 * time.Second,
		MaxIdleConnsPerHost: 50,
	}

	tlsClient = &http.Client{
		Transport: tr,
		//Timeout:   65 * time.Second,
	}
	return httpClient
}

func GetHttpClientInstance() *http.Client {
	if httpClient != nil {
		return httpClient
	}

	lock.Lock()
	defer lock.Unlock()
	if httpClient != nil {
		return httpClient
	}
	newDial := func(ctx context.Context, network, address string) (net.Conn, error) {
		separator := strings.LastIndex(address, ":")
		ip, err := dnsCache.FetchOneString(address[:separator])
		if err != nil {
			fmt.Println(fmt.Sprintf("parse address:%s--cause error:%s", address, err.Error()))
			return net.Dial(network, address)
		}
		return net.Dial(network, ip+address[separator:])
	}

	resolver := &net.Resolver{
		PreferGo: true,
		Dial:     newDial,
	}

	caCert, _ := ioutil.ReadFile("./certs/ca.pem")
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)
	cliCert, _ := tls.LoadX509KeyPair("./certs/cert.pem", "./certs/key.pem")
	config := &tls.Config{
		Certificates:       []tls.Certificate{cliCert},
		RootCAs:            caCertPool,
		InsecureSkipVerify: true,
	}

	tr := &http.Transport{
		Proxy:           http.ProxyFromEnvironment,
		TLSClientConfig: config,
		DialContext: (&net.Dialer{
			KeepAlive: 40 * time.Second,
			Resolver:  resolver,
		}).DialContext,
		MaxIdleConns:        200,
		IdleConnTimeout:     60 * time.Second,
		MaxIdleConnsPerHost: 20,
	}

	httpClient = &http.Client{
		Transport: tr,
	}
	return httpClient
}

func (r *DefaultRequestInfo) GetUrl() string {
	return r.Url
}

func (r *DefaultRequestInfo) GetMethod() HttpMethod {
	return r.Method
}

func (r *DefaultRequestInfo) GetHeader() map[string]string {
	return r.Headers
}

func (r *DefaultRequestInfo) doRequest(ctx context.Context) (*http.Response, error) {
	client := r.Client
	if client == nil {
		client = GetHttpClientInstance()
	}
	httpMethod := r.GetMethod()
	urlPath := r.GetUrl()
	paramsData := r.Data
	var reader io.Reader
	if httpMethod == GET {
		if paramsData != nil && len(paramsData) > 0 {
			idx := strings.Index(urlPath, "?")
			has := idx != -1
			var builder buffer.Buffer
			var i int = 0
			for k, v := range paramsData {
				builder.AppendString(k)
				builder.AppendString("=")
				builder.AppendString(v)
				i++
				if i < len(paramsData) {
					builder.AppendString("&")
				}
			}

			if has {
				urlPath = urlPath + "&" + builder.String()
			} else {
				urlPath = urlPath + "?" + builder.String()
			}
		}
	} else {
		data := url.Values{}
		for k, v := range paramsData {
			data.Add(k, v)
		}
		reader = strings.NewReader(data.Encode())
	}
	method := MethodMap[httpMethod]
	req, err := http.NewRequestWithContext(ctx, method, urlPath, reader)
	if err != nil {
		return nil, err
	}

	header := r.GetHeader()
	if header != nil && len(header) > 0 {
		for k, v := range header {
			req.Header.Add(k, v)
		}
	}
	resp, err := client.Do(req)
	return resp, err
}

func (r *DefaultRequestInfo) DoRequestWithCode() (int, error) {
	ctx, cancelFun := context.WithTimeout(context.TODO(), time.Minute)
	defer cancelFun()
	resp, err := r.doRequest(ctx)
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, nil
}

func (r *DefaultRequestInfo) DoRequest() ([]byte, error) {
	ctx, cancelFun := context.WithTimeout(context.TODO(), time.Minute)
	defer cancelFun()
	resp, err := r.doRequest(ctx)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	result, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type Runner func() error

type TimeTicker struct {
	Ticker   *time.Ticker
	Runner   Runner
	stopChan chan struct{}
}

func NewTimeTicker(ticker *time.Ticker, runner Runner) *TimeTicker {
	return &TimeTicker{
		Ticker:   ticker,
		Runner:   runner,
		stopChan: make(chan struct{}),
	}
}

func (t *TimeTicker) Start() {
	defer t.Ticker.Stop()
	for {
		select {
		case <-t.stopChan:
			return
		case <-t.Ticker.C:
			err := t.Runner()
			if err != nil {
				fmt.Println(err.Error())
			}
		}
	}
}

func (t *TimeTicker) Stop() {
	close(t.stopChan)
}

type RawRequestInfo struct {
	Client  *http.Client
	Url     string
	Method  HttpMethod
	Headers map[string]string
	Json    string
}

func (r *RawRequestInfo) IsRaw() bool {
	return true
}

func (r *RawRequestInfo) GetUrl() string {
	return r.Url
}

func (r *RawRequestInfo) GetMethod() HttpMethod {
	return r.Method
}

func (r *RawRequestInfo) GetHeader() map[string]string {
	return r.Headers
}

func (r *RawRequestInfo) doRequest(ctx context.Context) (*http.Response, error) {
	client := r.Client
	if client == nil {
		client = GetHttpClientInstance()
	}
	httpMethod := r.GetMethod()
	urlPath := r.GetUrl()
	reader := strings.NewReader(r.Json)
	method := MethodMap[httpMethod]
	req, err := http.NewRequestWithContext(ctx, method, urlPath, reader)
	if err != nil {
		return nil, err
	}

	header := r.GetHeader()
	if header != nil && len(header) > 0 {
		for k, v := range header {
			req.Header.Add(k, v)
		}
	}
	resp, err := client.Do(req)
	return resp, err
}

func (r *RawRequestInfo) DoRequestWithCode() (int, error) {
	ctx, cancelFun := context.WithTimeout(context.TODO(), 60*time.Second)
	defer cancelFun()
	resp, err := r.doRequest(ctx)
	if err != nil {
		return 0, err
	}

	return resp.StatusCode, nil
}

func (r *RawRequestInfo) DoRequest() ([]byte, error) {
	ctx, cancelFun := context.WithTimeout(context.TODO(), 60*time.Second)
	defer cancelFun()
	resp, err := r.doRequest(ctx)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	result, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func IsNum(str string) bool {
	_, err := strconv.ParseInt(str, 0, 64)
	return err == nil
}

func ToString(value interface{}) string {
	var key string
	if value == nil {
		return key
	}

	switch value.(type) {
	case float64:
		ft := value.(float64)
		key = strconv.FormatFloat(ft, 'f', -1, 64)
	case float32:
		ft := value.(float32)
		key = strconv.FormatFloat(float64(ft), 'f', -1, 64)
	case int:
		it := value.(int)
		key = strconv.Itoa(it)
	case uint:
		it := value.(uint)
		key = strconv.Itoa(int(it))
	case int8:
		it := value.(int8)
		key = strconv.Itoa(int(it))
	case uint8:
		it := value.(uint8)
		key = strconv.Itoa(int(it))
	case int16:
		it := value.(int16)
		key = strconv.Itoa(int(it))
	case uint16:
		it := value.(uint16)
		key = strconv.Itoa(int(it))
	case int32:
		it := value.(int32)
		key = strconv.Itoa(int(it))
	case uint32:
		it := value.(uint32)
		key = strconv.Itoa(int(it))
	case int64:
		it := value.(int64)
		key = strconv.FormatInt(it, 10)
	case uint64:
		it := value.(uint64)
		key = strconv.FormatUint(it, 10)
	case string:
		key = value.(string)
	case []byte:
		key = string(value.([]byte))
	}

	return key
}

func FindArgs(source, regexpStr string) []string {
	cp, err := regexp.Compile(regexpStr)
	if err != nil {
		return nil
	}

	var result []string
	matches := cp.FindAllStringSubmatch(source, -1)
	if matches == nil || len(matches) <= 0 {
		return result
	}

	for i, _ := range matches {
		for j, _ := range matches[i] {
			e := matches[i][j]
			size := len(e)
			result = append(result, e[2:size-1])
		}
	}

	return result
}
