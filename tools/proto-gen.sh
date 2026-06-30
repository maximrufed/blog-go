protoc -I. -Ithird_party/googleapis \
  --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out=allow_merge=true,merge_file_name=blog:./api/blog/v1 \
  api/blog/v1/blog.proto

mkdir -p internal/transport
cp api/blog/v1/blog.swagger.json internal/transport/blog.swagger.json
