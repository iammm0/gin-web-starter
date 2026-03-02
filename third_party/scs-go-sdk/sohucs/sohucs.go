package sohucs

type Region struct {
    Name              string
    SCSEndpoint       string
    SCSBucketEndpoint string
}

var BJCNC = Region{
    "bjcnc",
    "http://bjcnc.scs.sohucs.com",
    "",
}

var BJCTC = Region{
    "bjctc",
    "http://bjctc.scs.sohucs.com",
    "",
}

var BJCTC_IN = Region{
    "bjctc-in",
    "http://bjctc.scs-in.sohucs.com",
    "",
}

var BJCNC_IN = Region{
    "bjcnc-in",
    "http://bjcnc.scs-in.sohucs.com",
    "",
}

var SHCTC = Region{
    "shctc",
    "http://shctc.scs.sohucs.com",
    "",
}

var GZCTC = Region{
    "gzctc",
    "http://gzctc.scs.sohucs.com",
    "",
}

var CDN = Region{
    "cdn",
    "https://cs.sohu.com", // "http://10.16.42.181:8085",
    "",
}

var IAM = Region{
    "iam",
    "http://bjctc.iam.sohucs.com",
    "",
}

var Regions = map[string]Region{
    BJCNC.Name:    BJCNC,
    BJCTC.Name:    BJCTC,
    BJCTC_IN.Name: BJCTC_IN,
    BJCNC_IN.Name: BJCNC_IN,
    SHCTC.Name:    SHCTC,
    GZCTC.Name:    GZCTC,
}

type Auth struct {
    AccessKey, SecretKey string
}

