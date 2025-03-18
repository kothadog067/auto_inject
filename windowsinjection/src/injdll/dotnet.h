/// Application types detected by the ProcessAppType function.
typedef enum { AppTypeNative = 0, AppTypeFramework = 1, AppTypeCore = 2 } AppType;

/// Retrieves the DotNet app type detected from the current process.
AppType ProcessAppType();
