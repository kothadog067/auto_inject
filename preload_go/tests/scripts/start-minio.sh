#mkdir -p ./minio/data
#cp ./testdata/dev/test-svc.yaml ./minio/data/

# Start the minio server
docker run -d  --name=minio -p 9000:9000 -p 9090:9090 minio/minio server ./minio/data --console-address ":9090"

# Start the mc(Minio Client) container
docker run -dit --net=host --name=minio_client -v "$(pwd)/testdata/dev/:/minio/dev/" minio/mc

# Step 3: Connect mc (minio client) to minio server
docker exec minio_client mc config host add minio http://127.0.0.1:9000 minioadmin minioadmin

# Step 4: Create a new bucket named preload on minio host
docker exec minio_client mc mb minio/preload --insecure

# Step 5: Change access permissions of the bucket to be publicly accessible
docker exec minio_client mc anonymous set public minio/preload

# Step 6: Upload test files to the bucket
docker exec minio_client mc cp ./minio/dev/test-svc.yaml minio/preload/dev/test-svc.yaml
docker exec minio_client mc cp ./minio/dev/invalid.yaml minio/preload/dev/invalid.yaml

