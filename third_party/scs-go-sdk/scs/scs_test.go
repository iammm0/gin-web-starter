package scs

import (
	"fmt"
	"testing"
	"time"

	"gin-web-starter/third_party/scs-go-sdk/sohucs"
)

var auth_anningluo = sohucs.Auth{
	AccessKey: "+BjuG/+l8HfpjgjrzVFSZA==",
	SecretKey: "YPAYsF5Ce7ITZhxc3NqzyQ==",
	// UsrID       :   "1421638546332",
}

var auth_congcong = sohucs.Auth{
	AccessKey: "AnF5/c+jtWR/3sQhQWalGw==",
	SecretKey: "v+AaJenHKGn4i+YfDE5QnA==",
	// UsrID       :   "1381563020727",
}

func BenchmarkGetUsrInfo(t *testing.B) {
	client := New(auth_anningluo, sohucs.IAM)
	usrinfo, err := client.GetUserInfo()
	if err != nil {
		t.Errorf(err.Error())
	}

	fmt.Printf("usrinfo=\n")
	fmt.Printf("\t\t%s", usrinfo)
	time.Sleep(1 * time.Second)

}

func BenchmarkFreshCDN(t *testing.B) {
	distributionID := "653c90204422a"
	url := "scs://653c90204422a/anningluo-test-file-20150203-01"

	client := New(auth_congcong, sohucs.CDN)
	scsurl, err := sohucs.ParseSCSURL(url)

	var freshID string
	if err != nil {
		t.Errorf(err.Error())
	}
	freshID, err = client.FreshCDN(distributionID, scsurl)
	if err != nil {
		t.Errorf(err.Error())
	}
	fmt.Printf("freshID=%s\n", freshID)

	result, err := client.QueryFreshCDNResult(distributionID, freshID)
	if err != nil {
		t.Errorf(err.Error())
	}
	fmt.Println("result =", result)

	time.Sleep(1 * time.Second)
}

func BenchmarkEnableAuthorityBasic(t *testing.B) {
	bucketname := "anningluo-test"

	client := New(auth_anningluo, sohucs.BJCTC)
	bucket := client.Bucket(bucketname)
	var err error
	var stat string

	err = bucket.SetAuthority(true)
	if err != nil {
		t.Errorf(err.Error())
		return
	}
	fmt.Println("set Authority to read success")

	stat, err = bucket.GetAuthority()
	if err != nil {
		t.Errorf(err.Error())
		// return
	}
	fmt.Println("get Authority :", stat)

	time.Sleep(1 * time.Second)
}
func BenchmarkDisableAuthorityBasic(t *testing.B) {
	bucketname := "anningluo-test"

	client := New(auth_anningluo, sohucs.BJCTC)
	bucket := client.Bucket(bucketname)
	var (
		err  error
		stat string
	)
	err = bucket.SetAuthority(false)
	if err != nil {
		t.Errorf(err.Error())
		return
	}
	fmt.Println("set Authority to unread success")

	stat, err = bucket.GetAuthority()
	if err != nil {
		t.Errorf(err.Error())
		// return
	}
	fmt.Println("get Authority :", stat)

	time.Sleep(1 * time.Second)

}

func BenchmarkOriginHttp(t *testing.B) {
	// this is used to test a http request with detached
	//    request and response

	// 2015-02-04 test Get Bucket Info
	//    conn, err := net.Dial("tcp", "bjctc.scs.sohu.com")
	//    if err != nil {
	//        t.Errorf(err.Error())
	//    }
	//
	//    // prepare data
	//    req := &request {
	//        method :"GET",
}

func TestGetDistributionList(t *testing.T) {
	// cname := ""

	client := New(auth_congcong, sohucs.CDN)
	dist_list, err := client.GetDistributionList()
	if err != nil {
		t.Error("get error:", err, "; dist_list:", dist_list)
		return
	}
	fmt.Println("INFO: disttribution list result:", dist_list)
	return
}

func TestGetDistributionFromCName(t *testing.T) {
	cname := "mp53.baidu.com"

	client := New(auth_congcong, sohucs.CDN)
	dist, err := client.GetDistributionFromCName(cname)
	if err != nil {
		t.Error("get error:", err, "; dist:", dist)
		return
	}
	fmt.Println("INFO: disttribution resutl:", dist)
	return
}

func TestQueryFreshCDNResultFromCDNPath(t *testing.T) {
	cpath_org := "http://mp53.baidu.com/hello/world.jpg"

	cpath, err := sohucs.ParseCDNPath(cpath_org)
	if err != nil {
		t.Error(err)
		return
	}

	client := New(auth_congcong, sohucs.CDN)
	status, err := client.QueryFreshCDNResultFromCDNPath(cpath)

	if err != nil {
		t.Error(err)
		return
	}

	fmt.Println("INFO: fresh status:", status)
}

func TestQueryFreshCDNAllResult(t *testing.T) {
	distributionID := "d310b006bb985"

	client := New(auth_congcong, sohucs.CDN)
	status_list, err := client.QueryFreshCDNAllResult(distributionID)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Println("--------return ", len(status_list), " status--------")
	for _, status := range status_list {
		fmt.Println(status)
	}
	return
}

func TestQueryFreshCDNResult(t *testing.T) {
	distributionID := "d310b006bb985"
	requestID := "ac1ee827-f485-4332-814e-99ff0bdb14d3"

	client := New(auth_congcong, sohucs.CDN)
	status_list, err := client.QueryFreshCDNResult(distributionID, requestID)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Println("--------return ", len(status_list), " status--------")
	for key, status := range status_list {
		fmt.Println("key :", key, "status :", status)
	}
	return
}

func BenchmarkUnEscape(t *testing.B) {
	tmpStr := "%E6%9B%B4%E5%A4%9A%E6%8E%A8%E8%8D%90.jpg"
	unencodeStr := SohucsUnEscape(tmpStr)
	encodeStr := sohucsEscape(unencodeStr)
	if tmpStr != encodeStr {
		t.Error("translate not same")
	}
}
