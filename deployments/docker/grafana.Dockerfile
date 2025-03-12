FROM grafana/grafana:latest

# 创建必要的目录
RUN mkdir -p /etc/grafana/provisioning/dashboards /etc/grafana/provisioning/datasources

# 复制配置文件
COPY deployments/grafana/datasource.yaml /etc/grafana/provisioning/datasources/datasource.yaml
COPY deployments/grafana/dashboard.json /etc/grafana/provisioning/dashboards/dashboard.json
COPY deployments/grafana/dashboards.yaml /etc/grafana/provisioning/dashboards/dashboards.yaml 