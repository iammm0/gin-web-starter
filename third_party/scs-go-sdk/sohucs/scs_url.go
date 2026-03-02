package sohucs

import (
	"errors"
	"regexp"
	"strings"
)

const ScsurlHead = "scs://"

var EmptySCSURL = SCSURL{}

type SCSURL struct {
    Bucket string
    Object string
    IsDir  bool
}

func ParseSCSURL(url string) (scsurl SCSURL, err error) {
    scsurl = EmptySCSURL

    // check prefix
    if !strings.HasPrefix(url, ScsurlHead) {
        return EmptySCSURL, errors.New("scs url must start with " + ScsurlHead +
            ", but provide:" + url)
    }

    // seperator bucket and path
    urlWithOutHead := url[len(ScsurlHead):]

    bucketSeperator := strings.IndexAny(urlWithOutHead, "/")
    pathLength := len(urlWithOutHead)
    switch {
    case bucketSeperator == 0:
        return EmptySCSURL, errors.New("bad scs url format 1")

    case bucketSeperator == -1 && pathLength == 0:
        scsurl.IsDir = true
        return

    case bucketSeperator == -1 && pathLength > 0:
        scsurl.Bucket = urlWithOutHead
        scsurl.Object = ""
        scsurl.IsDir = true
    // return EmptySCSURL, errors.New("bad scs url format")

    case bucketSeperator > 0 && pathLength > bucketSeperator:
        scsurl.Bucket = urlWithOutHead[0 : bucketSeperator]
        scsurl.Object = urlWithOutHead[bucketSeperator + 1 : ]
        scsurl.IsDir = false

    default:
        return EmptySCSURL, errors.New("unknow error occur")
    }

    // check dir
    if strings.HasSuffix(scsurl.Object, "/") {
        scsurl.IsDir = true;
        scsurl.Object = scsurl.Object[0 : len(scsurl.Object) - 1]
    }
    if scsurl.Object == "" {
        scsurl.IsDir = true
    }

    // check format
    if scsurl.CheckSCSURL() {
        return scsurl, nil
    } else {
        return EmptySCSURL, errors.New("bad scs url format 2")
    }
}

func (scsurl SCSURL) CheckSCSURL() bool {
    if scsurl.Bucket == "" && scsurl.Object != "" {
        return false
    }

    return CheckBucket(scsurl.Bucket)
}

func (scsurl SCSURL) String() string {
    suffix := ""
    if scsurl.IsDir && scsurl.Object != "" {
        suffix = "/"
    }
    return scsurl.Bucket + "/" + scsurl.Object + suffix
}
func (scsurl SCSURL) Path() string {
    suffix := ""
    if scsurl.IsDir {
        suffix = "/"
    }
    return "/" + scsurl.Object + suffix
}

func CheckSCSURL(url string) bool {
    _, ok := ParseSCSURL(url)
    return ok == nil
}

func CheckBucket(bucketname string) bool {
    nameLength := len(bucketname)
    if nameLength > 63 && nameLength < 3 {
        return false
    }

    legalNamePattern := `^[0-9a-z][0-9a-z-.]{1,63}[0-9a-z]$`
    match, err := regexp.MatchString(legalNamePattern, bucketname)
    if !match || err != nil {
        return false
    }

    nonLegalNamePattern := `[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+|\.-|-\.`
    match, err = regexp.MatchString(nonLegalNamePattern, bucketname)
    if match || err != nil {
        return false
    }

    return true
}

