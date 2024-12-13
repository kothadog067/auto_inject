
try:
    print("Trying to inject ddtrace!")
    from ddtrace import patch_all
    patch_all()
    print("If we got here it might have worked!")
except ModuleNotFoundError:
    print("Could not find ddtrace module :-o ")
