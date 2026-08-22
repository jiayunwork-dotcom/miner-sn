# miner-sn

miner-sn 是高周疲劳损伤核算命令行工具：给定材料的 S–N 参数（Basquin 或两点拟合）、疲劳极限与抗拉强度，以及一组等幅块谱，按 Goodman 平均应力修正后用 Palmgren–Miner 法则累加总损伤 D，输出逐块寿命、分项损伤、总 D 与失效判定。

## 构建 / 运行 / 测试

```text
go build ./...
go run . damage example/steel-blocks.json   # CLI：核算示例钢两档块谱
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```

进容器后运行 `go build ./... && go test ./...`，再用 `go run . damage example/steel-blocks.json` 验证 CLI 输出总损伤 D ≈ 0.6673。
