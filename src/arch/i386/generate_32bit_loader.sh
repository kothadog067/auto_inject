#!/bin/bash

set -e

LIB_I386_NAME="launcher.preload.i386"
BASE64_FILE="$LIB_I386_NAME.so.tar.gz.base64"
SCRIPT_TARGET="32bitloader.sh"

# output assembly code to tmp file
echo "" > /tmp/$LIB_I386_NAME.asm 

# compile the assembly code to object file
nasm -f elf32 -o $LIB_I386_NAME.o /tmp/$LIB_I386_NAME.asm 

# link the object file to create a shared library
ld -m elf_i386 --shared -o $LIB_I386_NAME.so $LIB_I386_NAME.o 

# strip the shared library
strip --strip-unneeded $LIB_I386_NAME.so 

# compress the shared library
tar -czvf $LIB_I386_NAME.so.tar.gz $LIB_I386_NAME.so 

# base64 encode the compressed shared library
base64 -w 0 $LIB_I386_NAME.so.tar.gz > $BASE64_FILE 

echo "Generated $BASE64_FILE"

# Replace the content of the PAYLOAD variable in 32bitload.sh with the generated base64 file
sed -i.bak '/# PAYLOAD_START/,/# PAYLOAD_END/ c\
# PAYLOAD_START\
PAYLOAD="'"$(tr -d '\n' < "${BASE64_FILE}")"'"\
# PAYLOAD_END' $SCRIPT_TARGET

echo "Updated $SCRIPT_TARGET with the new payload!"

# remove artifacts
rm -rf $LIB_I386_NAME.so.tar.gz $LIB_I386_NAME.so /tmp/$LIB_I386_NAME.asm $LIB_I386_NAME.o $BASE64_FILE