FROM --platform=linux/x86_64 centos:centos6.10

RUN sed -i s/mirror.centos.org/vault.centos.org/g /etc/yum.repos.d/CentOS-*.repo && \
sed -i s/^#.*baseurl=http/baseurl=http/g /etc/yum.repos.d/CentOS-*.repo && \
sed -i s/^mirrorlist=http/#mirrorlist=http/g /etc/yum.repos.d/CentOS-*.repo && \
yum clean all && \
yum makecache

RUN yum install -y glibc.i686 glibc-devel.i686 libgcc.i686 libstdc++-devel.i686

RUN yum install -y gcc nasm

WORKDIR /root

# build 32bit binary
COPY ./32bit.c /root/
RUN gcc -m32 -o 32bit 32bit.c

# build nop shared library setup script and artifact
COPY ./generate_32bit_loader.sh /root/
COPY ./32bitloader.sh /root/
RUN chmod +x generate_32bit_loader.sh
RUN ./generate_32bit_loader.sh