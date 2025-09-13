package gins

import (
	"b/api/sqlite"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"howett.net/plist"
)

// 定义顶层结构体
type ActivationRecord struct {
	ActivationInfoXML []byte `plist:"ActivationInfoXML"`
}

// PlistData 对应 plist 文件的顶层数据喵
type PlistData struct {
	DeviceID DeviceID `plist:"DeviceID"`
}

// DeviceID 对应 DeviceID 部分的内容喵
type DeviceID struct {
	SerialNumber   string `plist:"SerialNumber"`
	UniqueDeviceID string `plist:"UniqueDeviceID"`
}

type DevInfo struct {
	UniqueDeviceID string `plist:"UniqueDeviceID"`
}

type PlistData2 struct {
	AccountToken          []byte `plist:"AccountToken"`
	AccountTokenSignature []byte `plist:"AccountTokenSignature"`
	DeviceCertificate     []byte `plist:"DeviceCertificate"`
}

type NewPlistData struct {
	AccountToken          []byte `plist:"AccountToken"`
	AccountTokenSignature []byte `plist:"AccountTokenSignature"`
	DeviceCertificate     []byte `plist:"DeviceCertificate"`
	FairPlayKeyData       []byte `plist:"FairPlayKeyData"`
}

func activateServer(c *gin.Context) {

	// 直接获取activation-info字段的内容
	activationInfo := c.PostForm("activation-info")
	// 解析plist
	var record ActivationRecord
	_, err := plist.Unmarshal([]byte(activationInfo), &record)
	if err != nil {
		panic(err)
	}
	// 打印activation-info的内容
	// fmt.Println("activation-info的内容：", activationInfo)

	// 定义变量来存放解析后的数据喵
	var data2 PlistData
	// 使用 plist.Unmarshal 直接从 []byte 解码喵
	if _, err := plist.Unmarshal(record.ActivationInfoXML, &data2); err != nil {
		zap.L().Error("解析 plist 错误：", zap.Error(err))
		return
	}

	// 打印解析结果
	zap.L().Info("解析结果：", zap.String("serialNumber", data2.DeviceID.SerialNumber))
	d, _ := sqlite.GetUploadByXLH(data2.DeviceID.SerialNumber)
	var data3 PlistData2
	zap.L().Info("----------------")
	// 使用 plist.Unmarshal 直接从 []byte 解码喵
	if _, err := plist.Unmarshal([]byte(d.Data), &data3); err != nil {
		zap.L().Error("解析 plist 错误：", zap.Error(err))
		return
	}
	// fmt.Println()
	zap.L().Info("----------------")

	// 定义模板
	plistTpl := `<plist version="1.0">
		<dict>
		  <key>iphone-activation</key>
		  <dict>
			<key>activation-record</key>
			<dict>
			  <key>AccountToken</key>
			  <data>DATA1</data>
			  <key>AccountTokenSignature</key>
			  <data>DATA2</data>
			  <key>AccountTokenCertificate</key>
			  <data>DATA3</data>
			  <key>DeviceCertificate</key>
			  <data>DATA4</data>
			</dict>
			<key>unbrick</key>
			<true/>
			<key>show-settings</key>
			<true/>
		  </dict>
		</dict>
		</plist>`

	c.Header("Content-Type", "application/xml")

	accountToken := base64.StdEncoding.EncodeToString(data3.AccountToken)
	accountTokenSignature := base64.StdEncoding.EncodeToString(data3.AccountTokenSignature)
	accountTokenCertificate := ""
	deviceCertificate := base64.StdEncoding.EncodeToString(data3.DeviceCertificate)
	// 使用 strings.Replace 来替换模板中的字段
	plistTpl = strings.Replace(plistTpl, "DATA1", accountToken, -1)
	plistTpl = strings.Replace(plistTpl, "DATA2", accountTokenSignature, -1)
	plistTpl = strings.Replace(plistTpl, "DATA3", accountTokenCertificate, -1)
	plistTpl = strings.Replace(plistTpl, "DATA4", deviceCertificate, -1)
	// 记录成功日志
	if err := sqlite.CreateLog(data2.DeviceID.SerialNumber, "设备激活成功"); err != nil {
		// 日志记录失败不影响主要功能，只打印错误
		fmt.Printf("记录日志失败: %v\n", err)
	}

	// 返回渲染后的模板喵
	c.String(http.StatusOK, plistTpl)
}

func downHandler(c *gin.Context) {

	// 读取raw格式的请求体数据
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "读取请求数据失败",
		})
		return
	}

	// 将raw数据转换为字符串
	rawStr := string(rawData)

	// 检查是否包含 AuthorizationRequest= 参数
	if len(rawStr) > 0 && strings.Contains(rawStr, "AuthorizationRequest=") {
		// 获取 AuthorizationRequest= 后面的值
		/* 		authIndex := strings.Index(rawStr, "AuthorizationRequest=")
		   		authValue := rawStr[authIndex+21:] // 跳过 "AuthorizationRequest=" 21个字符 */
		// sqlite.IsRzActive(authValue)       // 不处理
		c.String(200, "success")
		return
	} else if len(rawStr) > 0 && strings.Contains(rawStr, "sn=") {
		// 获取 sn= 后面的值
		snIndex := strings.Index(rawStr, "sn=")
		snValue := rawStr[snIndex+3:] // 跳过 "sn=" 三个字符
		upload, err := sqlite.GetUploadByXLH(snValue)
		if err != nil {
			c.String(200, "success")
			return
		}
		plistData := upload.Data
		// _ = plistData
		// 返回文件内容
		c.JSON(200, gin.H{
			"status": "success",
			"data":   plistData,
		})
	} else if len(rawStr) > 0 && strings.Contains(rawStr, "verify=") {
		verifyIndex := strings.Index(rawStr, "verify=")
		verifyValue := rawStr[verifyIndex+7:] // 跳过 "verify=" 六个字符
		active, err := sqlite.CheckXLHDataLength(verifyValue)
		if err != nil {
			c.String(200, "failure")
			return
		}
		// fmt.Println(verifyValue)
		if active {
			c.String(200, "success")
		} else {
			c.String(200, "failure")
		}
	} else if len(rawStr) > 0 && strings.Contains(rawStr, "verifyTicket=") {
		verifyIndex := strings.Index(rawStr, "verifyTicket=")

		verifyValue := rawStr[verifyIndex+13:] // 跳过 "verifyTicket=" 13个字符
		fmt.Println(verifyValue)
		active, err := sqlite.CheckXLHDataLength(verifyValue)
		if err != nil {
			c.String(200, "failure")
			return
		}
		fmt.Println(verifyValue)
		if active {
			c.String(200, "success")
		} else {
			c.String(200, "failure")
		}
	} else {
		c.String(200, "failure")
	}

}
