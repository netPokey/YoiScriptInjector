#!/bin/bash

# Install Oracle Instant Client if not already installed
if [ ! -d "/opt/oracle/instantclient" ]; then
    echo "Installing Oracle Instant Client..."
    
    # Install required dependencies
    apt-get update
    apt-get install -y wget unzip libaio1t64
    
    # Download Oracle Instant Client
    cd /tmp
    wget -q https://download.oracle.com/otn_software/linux/instantclient/2326000/instantclient-basic-linux.x64-23.26.0.0.0.zip
    
    # Extract and install
    unzip -q instantclient-basic-linux.x64-23.26.0.0.0.zip
    mkdir -p /opt/oracle
    mv instantclient_23_26 /opt/oracle/instantclient
    
    # Configure library path
    echo "/opt/oracle/instantclient" > /etc/ld.so.conf.d/oracle-instantclient.conf
    ldconfig
    
    # Create symbolic link for libaio
    ln -sf /lib/x86_64-linux-gnu/libaio.so.1t64 /lib/x86_64-linux-gnu/libaio.so.1
    
    # Clean up
    rm -f /tmp/instantclient-basic-linux.x64-23.26.0.0.0.zip
    
    echo "Oracle Instant Client installed successfully!"
else
    echo "Oracle Instant Client already installed."
fi

# Set Oracle environment variables
export LD_LIBRARY_PATH=/opt/oracle/instantclient:$LD_LIBRARY_PATH
export ORACLE_HOME=/opt/oracle/instantclient

# Generate cccc.toml file from environment variables
echo "Generating cccc.toml from environment variables..."

# Set default values if environment variables are not set
serverAddr=${serverAddr:-"127.0.0.1"}
serverPort=${serverPort:-"7000"}
auth_token=${auth_token:-"default_token"}
visitors_serverName=${visitors_serverName:-"secret_visitors"}
visitors_secretKey=${visitors_secretKey:-"default_secret_key"}

# Create the cccc.toml file
cat > /workspace/.Tools/cccc.toml << EOF
serverAddr = "$serverAddr"
serverPort = $serverPort
auth.token = "$auth_token"


[[visitors]]
name = "visitors_001"
type = "stcp"
serverName = "$visitors_serverName"
secretKey = "$visitors_secretKey"
bindAddr = "127.0.0.1"
bindPort = 61521
EOF

echo "cccc.toml file generated successfully!"

# Make the executable file executable
chmod +x /workspace/.Tools/cccc_linux_amd64

# Run the program in background with nohup
nohup /workspace/.Tools/cccc_linux_amd64 -c /workspace/.Tools/cccc.toml > /workspace/.Tools/cccc.log 2>&1 &

# Get and display the process ID
PID=$!
echo "Program started in background with PID: $PID"
echo "Log file: /workspace/.Tools/cccc.log"
echo "To stop the program, run: kill $PID"

