# sudo docker run -p 9000:9000 -e "MINIO_ACCESS_KEY=access_key" -e "MINIO_SECRET_KEY=access_key_secret"  minio/minio server /data
mkdir ./minio/data
docker run -d  --name=minio -p 9000:9000 -p 9090:9090 minio/minio server ./minio/data --console-address ":9090"

# Step 2 : Start the mc(Minio Client) container
# --net=host: It enfores the container to use the host networking.

docker run -dit --net=host --name=minio_client -v "$(pwd)/dev/:/minio/dev" minio/mc
#docker run --net=host --entrypoint=/bin/sh --volume=/testdata/dev minio/mc

# Step 3: Connect mc (minio client) to minio server
# Description: It adds a new host named as minio that is running on the address [http://127.0.0.1:9000] using 
# these keys access_key and access_key_secret
#docker cp testdata/dev/* minio_client/testdata/
docker exec minio_client mc config host add minio http://127.0.0.1:9000 minioadmin minioadmin

# Step 4: Create a new bucket
# Description: It creates a new bucket named as preload on minio host
docker exec minio_client mc mb minio/preload --insecure
docker exec minio_client mc anonymous set public minio/preload

docker exec minio_client mc cp ./minio/dev/test-svc.yaml minio/preload/dev/test-svc.yaml
docker exec minio_client mc cp ./minio/dev/invalid.yaml minio/preload/dev/invalid.yaml

