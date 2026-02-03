#include <dd/random.h>

#include <dd/log.h>

#include <bcrypt.h>

bool dd_random_bytes(uint8_t *buffer, size_t len) {
  BCRYPT_ALG_HANDLE handle;

  if (BCryptOpenAlgorithmProvider(&handle, BCRYPT_RNG_ALGORITHM, NULL, 0) != 0) {
    return false;
  }

  NTSTATUS status = BCryptGenRandom(handle, buffer, (ULONG)len, 0);
  BCryptCloseAlgorithmProvider(handle, 0);

  return status == 0;
}
