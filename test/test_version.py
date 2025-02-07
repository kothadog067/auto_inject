

def test_injector_version(
    build_library_image,
):
    logs, _ = build_library_image.run(
        ["/opt/datadog/apm/inject/process", "version"],
    )
    assert logs == "Injector version unknown\n"
