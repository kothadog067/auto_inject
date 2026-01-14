# Configure and fetch libcurl for minimal static build (HTTP only, no auth, no extras)
# This provides a minimal curl build to reduce binary size and attack surface

include(FetchContent)

FetchContent_Declare(
  curl
  URL https://curl.se/download/curl-8.5.0.tar.gz
  URL_HASH SHA256=05fc17ff25b793a437a0906e0484b82172a9f4de02be5ed447e0cab8c3475add
  DOWNLOAD_EXTRACT_TIMESTAMP TRUE
  OVERRIDE_FIND_PACKAGE
)

# Basic build configuration
set(BUILD_CURL_EXE OFF CACHE BOOL "Do not build curl executable" FORCE)
set(CURL_STATICLIB ON CACHE BOOL "Use libcurl as static library" FORCE)
set(CURL_STATIC_CRT ON CACHE BOOL "Use static CRT for libcurl" FORCE)
set(BUILD_TESTING OFF CACHE BOOL "Disable testing" FORCE)

# HTTP only - disable all other protocols
set(HTTP_ONLY ON CACHE BOOL "HTTP support only" FORCE)
set(CURL_DISABLE_FTP ON CACHE BOOL "Disable FTP" FORCE)
set(CURL_DISABLE_LDAP ON CACHE BOOL "Disable LDAP" FORCE)
set(CURL_DISABLE_LDAPS ON CACHE BOOL "Disable LDAPS" FORCE)
set(CURL_DISABLE_TELNET ON CACHE BOOL "Disable Telnet" FORCE)
set(CURL_DISABLE_DICT ON CACHE BOOL "Disable DICT" FORCE)
set(CURL_DISABLE_FILE ON CACHE BOOL "Disable FILE" FORCE)
set(CURL_DISABLE_TFTP ON CACHE BOOL "Disable TFTP" FORCE)
set(CURL_DISABLE_RTSP ON CACHE BOOL "Disable RTSP" FORCE)
set(CURL_DISABLE_POP3 ON CACHE BOOL "Disable POP3" FORCE)
set(CURL_DISABLE_IMAP ON CACHE BOOL "Disable IMAP" FORCE)
set(CURL_DISABLE_SMTP ON CACHE BOOL "Disable SMTP" FORCE)
set(CURL_DISABLE_SMB ON CACHE BOOL "Disable SMB" FORCE)
set(CURL_DISABLE_GOPHER ON CACHE BOOL "Disable Gopher" FORCE)
set(CURL_DISABLE_MQTT ON CACHE BOOL "Disable MQTT" FORCE)

# Disable authentication methods (we don't need them)
set(CURL_DISABLE_BASIC_AUTH ON CACHE BOOL "Disable Basic authentication" FORCE)
set(CURL_DISABLE_BEARER_AUTH ON CACHE BOOL "Disable Bearer authentication" FORCE)
set(CURL_DISABLE_DIGEST_AUTH ON CACHE BOOL "Disable Digest authentication" FORCE)
set(CURL_DISABLE_KERBEROS_AUTH ON CACHE BOOL "Disable Kerberos authentication" FORCE)
set(CURL_DISABLE_NEGOTIATE_AUTH ON CACHE BOOL "Disable Negotiate authentication" FORCE)
set(CURL_DISABLE_NTLM ON CACHE BOOL "Disable NTLM authentication" FORCE)
set(CURL_DISABLE_AWS ON CACHE BOOL "Disable AWS signature" FORCE)

# Disable features we don't need
set(CURL_DISABLE_COOKIES ON CACHE BOOL "Disable cookies" FORCE)
set(CURL_DISABLE_DOH ON CACHE BOOL "Disable DNS-over-HTTPS" FORCE)
set(CURL_DISABLE_MIME ON CACHE BOOL "Disable MIME API" FORCE)
set(CURL_DISABLE_NETRC ON CACHE BOOL "Disable .netrc parsing" FORCE)
set(CURL_DISABLE_PARSEDATE ON CACHE BOOL "Disable date parsing" FORCE)
set(CURL_DISABLE_PROXY ON CACHE BOOL "Disable proxy support" FORCE)
set(CURL_DISABLE_ALTSVC ON CACHE BOOL "Disable alt-svc" FORCE)
set(CURL_DISABLE_HSTS ON CACHE BOOL "Disable HSTS" FORCE)

# Disable optional dependencies
set(CURL_DISABLE_CRYPTO_AUTH ON CACHE BOOL "Disable crypto auth" FORCE)
set(CURL_USE_OPENSSL OFF CACHE BOOL "Don't use OpenSSL" FORCE)
set(CURL_USE_LIBSSH2 OFF CACHE BOOL "Don't use libssh2" FORCE)
set(CURL_ZLIB OFF CACHE BOOL "Don't use zlib" FORCE)
set(USE_NGHTTP2 OFF CACHE BOOL "Don't use nghttp2" FORCE)
SET(USE_LIBIDN2 OFF CACHE BOOL "" FORCE)
SET(CURL_ENABLE_SSL OFF CACHE BOOL "" FORCE)
SET(CURL_BROTLI OFF CACHE BOOL "" FORCE)
SET(CURL_ZSTD OFF CACHE BOOL "" FORCE)
SET(CURL_USE_LIBPSL OFF CACHE BOOL "" FORCE)
set(CURL_CA_PATH "none")
set(CURL_CA_PATH_SET FALSE CACHE BOOL "" FORCE)
set(CURL_DISABLE_INSTALL ON CACHE BOOL "" FORCE)
set(CURL_DISABLE_SRP ON CACHE BOOL "" FORCE)

# Fetch and make available
FetchContent_MakeAvailable(curl)
