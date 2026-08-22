# miner-sn

miner-sn 是一个高周疲劳损伤核算命令行工具：给定一种材料的 S–N 参数（Basquin 系数 σf' 与指数 b，或由两个 (S,N) 测点在 log–log 坐标上拟合出的直线）、疲劳极限 Se 与抗拉强度 σuts，再给出一组等幅块谱（应力幅 σa、平均应力 σm、循环数 n），程序按 Goodman 平均应力修正后，用 Palmgren–Miner 法则累加总损伤 D，并给出是否失效（D ≥ 1）与残余寿命比 1−D。输入是单个 JSON 文件，输出是逐块与汇总的文本报告；所有校验失败（参数非法、文件不存在、JSON 结构错误）都写到 stderr 并以非零退出码结束。

- 输入：一个 JSON 文件，含 `material`（`uts`、`fatigue_limit`，以及 `basquin` 或 `sn_points` 二选一）和 `blocks` 数组（每块含 `sigma_a`、`sigma_m`、`n`）。应力单位为 MPa，循环数为次数。示例见 `example/steel-blocks.json`。
- 输出：每块的 Goodman 等效幅值 σa,eq、寿命 Nf、分项损伤 d_i = n/Nf，以及总损伤 D、失效判定和残余寿命比。
- 边界：等幅块谱累加，不做雨流计数全谱；单材料核算，不做多材料、不做概率框图、不做设备台账。

## 用法

```text
go run . damage example/steel-blocks.json
```

打印示例钢的两档块谱报告：期望总损伤 D ≈ 0.667（明确位于 0 与 1 之间）、未失效、残余寿命比 ≈ 0.333。

一个使用 `sn_points` 替代显式 Basquin 参数的材料写法（二选一，不可同时给出）：

```json
{
  "material": {
    "name": "steel",
    "uts": 800.0,
    "fatigue_limit": 200.0,
    "sn_points": {
      "points": [
        { "s": 400.0, "n": 10000 },
        { "s": 250.0, "n": 1000000 }
      ]
    }
  },
  "blocks": [
    { "sigma_a": 350.0, "sigma_m": 100.0, "n": 3000 }
  ]
}
```

## 关键约定

- **Basquin**：σa = σf'·(2Nf)^b，要求 b < 0、σf' > 0。由两点拟合时，斜率 b = log(S2/S1)/log(N2/N1)，截距回代 σf'，与显式 Basquin 参数在数值上互转一致。
- **疲劳极限**：σa ≤ Se 的块寿命视为无穷，贡献 0；全谱都低于 Se 且无平均应力时 D 必为 0。
- **Goodman**：σa,eq = σa/(1 − σm/σuts)。拉应力（σm > 0）缩短寿命，压缩应力延长寿命；σm ≥ σuts 直接报错（分母非正）。
- **Miner 累加**：D = Σ n_i/Nf(σa,eq,i)。D ≥ 1 判定失效；未失效时给出残余寿命比 1−D。每块独立累加，故交换块顺序 D 不变；某块循环数放大 k 倍，仅该块分项损伤放大 k 倍。
- 材料参数（σuts、Se、Basquin）必须属于同一材料，混用不同来源会得到错误的寿命估计。

## 构建 / 测试

```text
go build ./...
go test ./...
```

纯标准库实现，无第三方依赖，默认 `CGO_ENABLED=0`，可在 `golang:1.21-alpine` 镜像内直接构建运行。
