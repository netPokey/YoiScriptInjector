#!/bin/bash

# Script Injector 跨平台编译脚本

APP_NAME="script-injector"
VERSION="1.0.0"
OUTPUT_DIR="dist"
BUILD_DIR="build_tmp"

# 清理并创建目录
rm -rf $OUTPUT_DIR $BUILD_DIR
mkdir -p $OUTPUT_DIR $BUILD_DIR

echo "========================================"
echo "  Script Injector 编译脚本 v${VERSION}"
echo "========================================"
echo ""

# 编译函数
build() {
    local os=$1
    local arch=$2
    local ext=$3
    
    output_name="${APP_NAME}-${os}-${arch}${ext}"
    echo -n "  编译 ${output_name} ... "
    
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -ldflags="-s -w" -o "${BUILD_DIR}/${output_name}" . 2>/dev/null
    
    if [ $? -eq 0 ]; then
        size=$(ls -lh "${BUILD_DIR}/${output_name}" | awk '{print $5}')
        echo "✓ (${size})"
        return 0
    else
        echo "✗ 失败"
        return 1
    fi
}

# Linux
echo "[Linux]"
build linux amd64 ""
build linux arm64 ""

# macOS
echo ""
echo "[macOS]"
build darwin amd64 ""
build darwin arm64 ""

# Windows
echo ""
echo "[Windows]"
build windows amd64 ".exe"
build windows arm64 ".exe"

# 创建发布包
echo ""
echo "[创建发布包]"

for file in ${BUILD_DIR}/${APP_NAME}-*; do
    if [ -f "$file" ]; then
        filename=$(basename "$file")
        # 获取平台名 (去掉 script-injector- 前缀和 .exe 后缀)
        platform=$(echo $filename | sed "s/${APP_NAME}-//" | sed 's/\.exe$//')
        pkg_name="${APP_NAME}-${VERSION}-${platform}"
        pkg_dir="${BUILD_DIR}/${pkg_name}"
        
        mkdir -p "$pkg_dir"
        cp "$file" "$pkg_dir/"
        cp -r static "$pkg_dir/"
        cp -r templates "$pkg_dir/"
        
        # 创建压缩包
        cd $BUILD_DIR
        if [[ "$filename" == *".exe" ]]; then
            zip -rq "../${OUTPUT_DIR}/${pkg_name}.zip" "$pkg_name" 2>/dev/null
            echo "  ✓ ${pkg_name}.zip"
        else
            tar -czf "../${OUTPUT_DIR}/${pkg_name}.tar.gz" "$pkg_name" 2>/dev/null
            echo "  ✓ ${pkg_name}.tar.gz"
        fi
        cd ..
    fi
done

# 清理临时目录
rm -rf $BUILD_DIR

# 显示结果
echo ""
echo "========================================"
echo "  编译完成！输出目录: ${OUTPUT_DIR}/"
echo "========================================"
echo ""
ls -lh ${OUTPUT_DIR}/
echo ""
echo "使用说明:"
echo "  1. 下载对应平台的压缩包"
echo "  2. 解压后运行可执行文件"
echo "  3. 访问 http://localhost:8080"
