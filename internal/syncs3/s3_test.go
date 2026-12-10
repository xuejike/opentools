package syncs3

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	// 测试有效配置
	config := DefaultConfig()
	config.Endpoint = "https://s3.example.com"
	config.Bucket = "test-bucket"
	config.AccessKey = "access-key"
	config.SecretKey = "secret-key"
	
	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if client == nil {
		t.Fatal("client should not be nil")
	}
	
	// 测试缺少端点
	config2 := DefaultConfig()
	config2.Bucket = "test"
	config2.AccessKey = "key"
	config2.SecretKey = "secret"
	_, err = NewClient(config2)
	if err == nil {
		t.Error("expected error for missing endpoint")
	}
	
	// 测试缺少存储桶
	config3 := DefaultConfig()
	config3.Endpoint = "https://s3.example.com"
	config3.AccessKey = "key"
	config3.SecretKey = "secret"
	_, err = NewClient(config3)
	if err == nil {
		t.Error("expected error for missing bucket")
	}
	
	// 测试缺少凭据
	config4 := DefaultConfig()
	config4.Endpoint = "https://s3.example.com"
	config4.Bucket = "test"
	_, err = NewClient(config4)
	if err == nil {
		t.Error("expected error for missing credentials")
	}
}

func TestQiniuConfig(t *testing.T) {
	config := QiniuConfig("access", "secret", "my-bucket")
	
	if config.Endpoint != "https://s3.qbox.me" {
		t.Errorf("expected qiniu endpoint, got %s", config.Endpoint)
	}
	if config.Region != "cn-east-1" {
		t.Errorf("expected region cn-east-1, got %s", config.Region)
	}
	if config.Bucket != "my-bucket" {
		t.Errorf("expected bucket my-bucket, got %s", config.Bucket)
	}
	if config.AccessKey != "access" {
		t.Errorf("expected access key 'access', got %s", config.AccessKey)
	}
}

func TestObjectPath(t *testing.T) {
	config := DefaultConfig()
	config.Endpoint = "https://s3.example.com"
	config.Bucket = "test-bucket"
	config.AccessKey = "key"
	config.SecretKey = "secret"
	
	client, _ := NewClient(config)
	
	// 无前缀
	path := client.objectPath("file.txt")
	expected := "/test-bucket/file.txt"
	if path != expected {
		t.Errorf("expected %s, got %s", expected, path)
	}
	
	// 有前缀
	config.Prefix = "sync/"
	client2, _ := NewClient(config)
	path = client2.objectPath("file.txt")
	expected = "/test-bucket/sync/file.txt"
	if path != expected {
		t.Errorf("expected %s, got %s", expected, path)
	}
}

func TestBucketPath(t *testing.T) {
	config := DefaultConfig()
	config.Endpoint = "https://s3.example.com"
	config.Bucket = "test-bucket"
	config.AccessKey = "key"
	config.SecretKey = "secret"
	
	client, _ := NewClient(config)
	
	path := client.bucketPath()
	expected := "/test-bucket"
	if path != expected {
		t.Errorf("expected %s, got %s", expected, path)
	}
}

func TestGetCanonicalHeaders(t *testing.T) {
	config := DefaultConfig()
	config.Endpoint = "https://s3.example.com"
	config.Bucket = "test"
	config.AccessKey = "key"
	config.SecretKey = "secret"
	
	client, _ := NewClient(config)
	
	// 创建测试请求
	req, _ := client.newRequest("GET", "/test", nil)
	
	canonical, signed := client.getCanonicalHeaders(req)
	
	// 检查包含 host
	if canonical == "" {
		t.Error("canonical headers should not be empty")
	}
	if signed == "" {
		t.Error("signed headers should not be empty")
	}
}

func TestHashSHA256(t *testing.T) {
	data := []byte("hello world")
	hash := hashSHA256(data)
	
	// SHA256 应该是 64 个十六进制字符
	if len(hash) != 64 {
		t.Errorf("expected hash length 64, got %d", len(hash))
	}
	
	// 相同数据应该产生相同哈希
	hash2 := hashSHA256(data)
	if hash != hash2 {
		t.Error("hash should be deterministic")
	}
	
	// 不同数据应该产生不同哈希
	hash3 := hashSHA256([]byte("different"))
	if hash == hash3 {
		t.Error("different data should produce different hash")
	}
}

func TestHmacSHA256(t *testing.T) {
	key := []byte("secret-key")
	data := []byte("hello world")
	
	mac := hmacSHA256(key, data)
	
	// HMAC-SHA256 应该是 32 字节
	if len(mac) != 32 {
		t.Errorf("expected MAC length 32, got %d", len(mac))
	}
	
	// 相同输入应该产生相同输出
	mac2 := hmacSHA256(key, data)
	if string(mac) != string(mac2) {
		t.Error("HMAC should be deterministic")
	}
	
	// 不同输入应该产生不同输出
	mac3 := hmacSHA256(key, []byte("different"))
	if string(mac) == string(mac3) {
		t.Error("different data should produce different MAC")
	}
}

func TestGetSigningKey(t *testing.T) {
	config := DefaultConfig()
	config.Endpoint = "https://s3.example.com"
	config.Bucket = "test"
	config.AccessKey = "key"
	config.SecretKey = "secret"
	config.Region = "us-east-1"
	
	client, _ := NewClient(config)
	
	key := client.getSigningKey("20231210")
	
	// 签名密钥应该是 32 字节
	if len(key) != 32 {
		t.Errorf("expected signing key length 32, got %d", len(key))
	}
	
	// 相同输入应该产生相同输出
	key2 := client.getSigningKey("20231210")
	if string(key) != string(key2) {
		t.Error("signing key should be deterministic")
	}
	
	// 不同日期应该产生不同密钥
	key3 := client.getSigningKey("20231211")
	if string(key) == string(key3) {
		t.Error("different dates should produce different keys")
	}
}

func TestGetPayloadHash(t *testing.T) {
	config := DefaultConfig()
	config.Endpoint = "https://s3.example.com"
	config.Bucket = "test"
	config.AccessKey = "key"
	config.SecretKey = "secret"
	
	client, _ := NewClient(config)
	
	// 测试空载荷
	req, _ := client.newRequest("GET", "/test", nil)
	hash := client.getPayloadHash(req)
	if hash == "" {
		t.Error("payload hash should not be empty")
	}
}

func TestGetCanonicalQueryString(t *testing.T) {
	config := DefaultConfig()
	config.Endpoint = "https://s3.example.com"
	config.Bucket = "test"
	config.AccessKey = "key"
	config.SecretKey = "secret"
	
	client, _ := NewClient(config)
	
	// 测试带参数的请求
	req, _ := client.newRequest("GET", "/test?prefix=abc&max-keys=10", nil)
	qs := client.getCanonicalQueryString(req)
	
	if qs == "" {
		t.Error("query string should not be empty")
	}
}
