# Echo Server Setup

A quick reference guide for setting up and running a Go web server using the [Echo Framework](https://echo.labstack.com/).

Official Quickstart Guide: [Echo Quickstart](https://echo.labstack.com/guide/quickstart/#hello-world)

---

## 1. Requirements
* **Go**: 1.25 or newer is recommended.
* Verify your Go installation version:
  ```bash
  go version
  ```

## 2. Installation
Initialize your Go module (if not already done) and download the Echo v5 package:
```bash
go mod init <module-name>
go get github.com/labstack/echo/v5
```

## 3. Basic Hello World Setup (`main.go`)
Below is a minimal setup for an Echo server (configured for port `800` as in this project):

```go
package main

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	// Create an Echo instance
	e := echo.New()

	// Add Middleware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// Define Route
	e.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!"})
	})

	// Start Server on Port 800
	if err := e.Start(":800"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
```

## 4. Running the Server
Run your application using the standard Go run command:
```bash
go run cmd/main.go
```

## 5. Verifying the Server
You can check if the server is running by sending a request:
```bash
curl http://localhost:800/
```
Expected response:
```json
{"message":"Hello, World!"}
```

``` delete >_ file
find . -name "._*" -delete
```