package sohucs

import (
	"errors"
	"strings"
)

var EmptyCDNPath = CDNPath{}

// a cdnpath is $Protocol://$CName/$Object[/ if IsDir]
type CDNPath struct {
	Protocol string
	CName    string
	Object   string
	IsDir    bool
}

func ParseCDNPath(path string) (cdnpath CDNPath, err error) {
	cdnpath = EmptyCDNPath

	// get Protocol
	index := strings.Index(path, "://")
	pathWithOutHead := ""
	if index != -1 {
		cdnpath.Protocol = path[0:index]
		pathWithOutHead = path[index+3:]
	} else {
		cdnpath.Protocol = ""
		pathWithOutHead = path
	}

	// seperator cname and object
	pathSeperator := strings.IndexAny(pathWithOutHead, "/")
	pathLength := len(pathWithOutHead)
	switch {
	case pathSeperator == 0:
		return EmptyCDNPath, errors.New("empty CName")

	case pathSeperator == -1 && pathLength == 0:
		cdnpath.IsDir = true
		return

	case pathSeperator == -1 && pathLength > 0:
		cdnpath.CName = pathWithOutHead
		cdnpath.Object = ""
		cdnpath.IsDir = true

	case pathSeperator > 0 && pathLength > pathSeperator:
		cdnpath.CName = pathWithOutHead[0:pathSeperator]
		cdnpath.Object = pathWithOutHead[pathSeperator+1:]
		cdnpath.IsDir = false

	default:
		return EmptyCDNPath, errors.New("unknow error occur")
	}

	// check dir
	if strings.HasSuffix(cdnpath.Object, "/") {
		cdnpath.IsDir = true
		cdnpath.Object = cdnpath.Object[0 : len(cdnpath.Object)-1]
	}
	if cdnpath.Object == "" {
		cdnpath.IsDir = true
	}

	// check format
	if cdnpath.CName == "" && cdnpath.Object != "" {
		return cdnpath, errors.New("bad cdnpath without CName")
	}
	return
}

func (cpath CDNPath) String() string {
	suffix := ""
	if cpath.IsDir && cpath.Object != "" {
		suffix = "/"
	}
	protocol_suffix := "://"
	if cpath.Protocol == "" {
		protocol_suffix = ""
	}
	cname_seperator := "/"
	if cpath.CName == "" {
		cname_seperator = ""
	}

	return cpath.Protocol + protocol_suffix + cpath.CName + cname_seperator + cpath.Object + suffix
}

func (cpath *CDNPath) Path() string {
	suffix := ""
	if cpath.IsDir && cpath.Object != "" {
		suffix = "/"
	}
	return "/" + cpath.Object + suffix
}

func IsSameWithoutProtocol(cpath1 CDNPath, cpath2 CDNPath) bool {
	return cpath1.CName == cpath2.CName && cpath1.Object == cpath2.Object && cpath1.IsDir == cpath2.IsDir
}

func (cpath *CDNPath) ToSCSURL() (scsurl SCSURL) {
	scsurl = SCSURL{}
	scsurl.Bucket = cpath.CName
	scsurl.Object = cpath.Object
	scsurl.IsDir = cpath.IsDir
	return
}
