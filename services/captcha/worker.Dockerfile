FROM node:22-alpine
WORKDIR /app
COPY python/src/chery_vehicle_sdk/captcha_worker.cjs /app/worker.cjs
RUN mkdir -p /run/captcha && chown 10001:10001 /run/captcha
USER 10001:10001
ENV CAPTCHA_WORKER_SOCKET=/run/captcha/engine.sock TZ=UTC
ENTRYPOINT ["node", "--no-addons", "--max-old-space-size=96", "/app/worker.cjs", "--socket"]
