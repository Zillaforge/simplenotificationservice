# Fork from golang net/smtp

## 拆分 auth模式

原生都 carm_md5與 plain寫在auth.go，故拆分開來

## Auth interface變更

新增兩個 function

- InsecureSkipVerify() bool => 是否要略過 TLS驗證
- HasAuth() bool => 是否有帶 username與 password

## smtp.go修改內容

都修改在 `SendMail(addr string, a Auth, from string, to []string, msg []byte) error`

- 辨識是否需要啟動 Insecure skip verify

```
    config := &tls.Config{ServerName: c.serverName}
    if a != nil {
        config.InsecureSkipVerify = a.InsecureSkipVerify()
    }
```

- 辨識是否無 username與 password

```
    if a != nil && a.HasAuth() && c.ext != nil {
		if _, ok := c.ext["AUTH"]; !ok {
			return errors.New("smtp: server doesn't support AUTH")
		}
		if err = c.Auth(a); err != nil {
			return err
		}
	}
```