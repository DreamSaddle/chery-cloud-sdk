FROM python:3.12-slim
WORKDIR /app
COPY python /src/python
RUN pip install --no-cache-dir '/src/python[protocol]' && useradd --uid 10001 --create-home captcha && mkdir -p /run/captcha && chown 10001:10001 /run/captcha
USER 10001:10001
ENV CAPTCHA_WORKER_SOCKET=/run/captcha/engine.sock OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1
ENTRYPOINT ["chery-captcha-service", "--host", "0.0.0.0", "--port", "6580"]
