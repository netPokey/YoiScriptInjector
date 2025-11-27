FROM golang:1.24

# Install code-server and extensions
RUN curl -fsSL https://code-server.dev/install.sh | sh \
    && code-server --install-extension golang.go \
    && code-server --install-extension cnbcool.cnb-welcome \
    && code-server --install-extension formulahendry.code-runner \
    && code-server --install-extension ms-kubernetes-tools.vscode-kubernetes-tools \
    && code-server --install-extension Tencent-Cloud.coding-copilot@3.11.12411249

RUN apt-get update && \
    apt-get install -y wget unzip lsof nload htop net-tools dnsutils openssh-server \
            build-essential curl git gcc libc6-dev \
            pkg-config libssl-dev ca-certificates vim && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

# Set Go development environment variables
ENV GOROOT="/usr/local/go"
ENV GOPATH="/root/go"
ENV PATH="$GOROOT/bin:$GOPATH/bin:$PATH"
ENV GO111MODULE=on
ENV GO_BINARY_PATH="/usr/local/go/bin/go"

# Create GOPATH directories
RUN mkdir -p $GOPATH/src $GOPATH/bin $GOPATH/pkg

# Install VS Code Go tools
# Reference: https://github.com/golang/vscode-go/blob/master/docs/tools.md
RUN go install -v github.com/uudashr/gopkgs/cmd/gopkgs@v2 \
    && go install -v github.com/ramya-rao-a/go-outline@latest \
    && go install -v github.com/cweill/gotests/gotests@latest \
    && go install -v github.com/fatih/gomodifytags@latest \
    && go install -v github.com/josharian/impl@latest \
    && go install -v github.com/haya14busa/goplay/cmd/goplay@latest \
    && go install -v github.com/go-delve/delve/cmd/dlv@latest \
    && go install -v github.com/golangci/golangci-lint/cmd/golangci-lint@latest \
    && go install -v golang.org/x/tools/gopls@latest \
    && go install -v golang.org/x/tools/cmd/goimports@latest \
    && go install -v honnef.co/go/tools/cmd/staticcheck@latest \
    && go install -v google.golang.org/protobuf/cmd/protoc-gen-go@latest \
    && go install -v google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Clean up Go caches and temporary files
RUN go clean -cache -modcache && \
    rm -rf $GOPATH/src $GOPATH/pkg /root/.cache/go /root/.cache/go-build