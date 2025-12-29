using System;

/// <summary>
/// Test application for .NET instrumentation.
/// 
/// This app tests both scenarios:
/// 1. When compiled as "SkipMe.dll" - should be skipped by workload selection rules
/// 2. When compiled as "HelloWorld.dll" - should be instrumented
/// 
/// The app detects whether Datadog tracer is loaded and reports the result.
/// </summary>
class Program
{
    static void Main(string[] args)
    {
        try
        {
            // Attempt to detect if Datadog Tracer is loaded
            var assembly = System.Reflection.Assembly.Load("Datadog.Trace");
            Console.WriteLine("Datadog Tracer is available.");

            try
            {
                var tracerType = assembly.GetType("Datadog.Trace.Tracer");
                var versionProperty = tracerType?.GetProperty("TracerVersion");
                if (versionProperty != null)
                {
                    Console.WriteLine($"Datadog Tracer version: {versionProperty.GetValue(null)}");
                }
            }
            catch (Exception)
            {
                Console.WriteLine("Datadog Tracer is present but version info is unavailable.");
            }
        }
        catch (Exception)
        {
            Console.WriteLine("Datadog Tracer is NOT available.");
        }
    }
}

