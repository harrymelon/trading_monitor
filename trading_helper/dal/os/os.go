package os

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"log"
	stdos "os"
	"path/filepath"
	"strings"
	"trading_helper/consts"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/luci/go-render/render"
)

var (
	OsClient *oss.Client
	OsBucket *oss.Bucket
)

func MustInit() {
	if useLocalObjectStore() {
		log.Printf("[ObjectStore] use local config dir: %s", localConfigDir())
		return
	}

	var err error
	OsClient, err = oss.New(consts.AliOSEndPoint1, consts.AliAk, consts.AliSk)
	if err != nil {
		log.Printf("[oss.New] Error: %s\n", err.Error())
		panic(err)
	}

	// yourBucketName填写存储空间名称。
	OsBucket, err = OsClient.Bucket(consts.BucketName)
	if err != nil {
		log.Printf("[OsClient.Bucket] Error: %s\n", err.Error())
		panic(err)
	}
}

func GetOsObject(key string, result interface{}) error {
	if useLocalObjectStore() {
		data, err := ioutil.ReadFile(localObjectPath(key))
		if err != nil {
			log.Printf("[GetOsObject] read local err: %s\n", err.Error())
			return err
		}
		if err = json.Unmarshal(data, result); err != nil {
			log.Printf("[GetOsObject] unmarshal local err: %s\n", err.Error())
			return err
		}
		log.Printf("[GetOsObject] local result: %s", render.Render(result))
		return nil
	}

	body, err := OsBucket.GetObject(key)
	if err != nil {
		log.Printf("[GetOsObject] get err: %s\n", err.Error())
		return err
	}
	// 数据读取完成后，获取的流必须关闭，否则会造成连接泄漏，导致请求无连接可用，程序无法正常工作。
	defer body.Close()

	data, err := ioutil.ReadAll(body)
	if err != nil {
		log.Printf("[GetOsObject] read all err: %s\n", err.Error())
		return err
	}

	err = json.Unmarshal(data, result)
	if err != nil {
		log.Printf("[GetOsObject] unmarshal err: %s\n", err.Error())
		return err
	}

	log.Printf("[GetOsObject] result: %s", render.Render(result))
	return nil
}

func PutObject(key string, value []byte) (err error) {
	if useLocalObjectStore() {
		path := localObjectPath(key)
		if err = stdos.MkdirAll(filepath.Dir(path), 0755); err != nil {
			log.Printf("[PutObject] mkdir local err: %s\n", err.Error())
			return err
		}
		if err = ioutil.WriteFile(path, value, 0644); err != nil {
			log.Printf("[PutObject] write local err: %s\n", err.Error())
			return err
		}
		log.Printf("[PutObject] write local success: %s\n", path)
		return nil
	}

	for i := 1; i <= 3; i++ {
		err = OsBucket.PutObject(key, bytes.NewReader(value))
		if err != nil {
			log.Printf("[PutObject] Error: %s\n", err.Error())
			continue
		}
		break
	}

	return err
}

func useLocalObjectStore() bool {
	backend := strings.ToLower(strings.TrimSpace(stdos.Getenv("CONFIG_BACKEND")))
	return backend == "local" || backend == "file" || backend == "test"
}

func localConfigDir() string {
	dir := strings.TrimSpace(stdos.Getenv("LOCAL_CONFIG_DIR"))
	if dir == "" {
		return "file"
	}
	return dir
}

func localObjectPath(key string) string {
	cleanKey := filepath.Clean(key)
	return filepath.Join(localConfigDir(), cleanKey)
}
