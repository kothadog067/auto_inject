
static void __attribute__((constructor)) init_datadog() {
    instrument_datadog("glibc:2.35");
}
