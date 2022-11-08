# sudo docker run -p 9000:9000 -e "MINIO_ACCESS_KEY=access_key" -e "MINIO_SECRET_KEY=access_key_secret"  minio/minio server /data
docker run -d -p 9000:9000 -p 9090:9090 minio/minio server ./minio/data --console-address ":9090"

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
# Description: It creates a new bucket named as newbucket on minio host
docker exec minio_client mc mb minio/preload

# Step 5: Copy a local file on minio server
# Description: It copies a file named as 123.txt to the newly created bucket named as newbucket
docker exec minio_client mc cp ./minio/dev/test-svc.yaml minio/preload/dev/test-svc.yaml

