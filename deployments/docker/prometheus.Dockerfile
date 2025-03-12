FROM prom/prometheus:latest

# 复制配置文件（使用小写文件名）
COPY deployments/prometheus/prometheus.yml /etc/prometheus/prometheus.yml 