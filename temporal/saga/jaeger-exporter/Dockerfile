FROM python:3.11-slim
WORKDIR /app
COPY exporter.py .
RUN pip install requests
CMD ["python", "exporter.py"]
