
static void __attribute__((constructor)) init_datadog(void) {
    instrument_datadog("libc");
}
