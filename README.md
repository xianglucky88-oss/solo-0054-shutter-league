# Shutter League · 野外摄影联赛

在限时比赛中移动、等待或拍摄移动主体，调镜头、快门与增益，在接触印样中挑选展照并交卷。

## 启动

```sh
go run .
```

浏览器打开 `http://127.0.0.1:8054`。本机单局运行，刷新保留当前局，重启服务开启新局。可用 `-addr` 修改监听地址。

## 操作

开局后查看当前光照和主体的距离、姿态与移动等级。选择镜头、快门和增益，再点击主体的 Take photo。拍完可换地点；在 Contact sheet 加入最多三张不同主体的照片，查看任务加分并 Submit exhibition。

## 构建与检查

```sh
go build -o bin/shutter-league .
```

主流程和领域约定见 [PROJECT_SPEC.md](PROJECT_SPEC.md)。
