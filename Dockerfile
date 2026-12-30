FROM golang:1.22-alpine

WORKDIR /app

COPY main.go ./

ADD configs.tar.gz /app/config/

RUN go build -o /app/server main.go

ENV PORT=8080 \
	APP_ENV=development

VOLUME ["/app/data"]

EXPOSE 8080

ENTRYPOINT ["/app/server"]

CMD ["--mode=standard", "--verbose"]


