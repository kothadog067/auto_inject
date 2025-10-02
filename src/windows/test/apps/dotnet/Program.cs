using System;
using System.Reflection;

namespace Program { 
    class Geeks { 
        static void Main(string[] args) { 
            try
            {
                // Try to get a known type from the Datadog.Trace package
                var tracerType = Type.GetType("Datadog.Trace.Tracer, Datadog.Trace");

                if (tracerType != null)
                {
                    Assembly datadogAssembly = Assembly.GetAssembly(tracerType);
                    Version version = datadogAssembly.GetName().Version;

                    Console.WriteLine($"Datadog.Trace is available. Version: {version}");
                }
                else
                {
                    Console.WriteLine("Datadog.Trace is not available.");
                }
            }
            catch (Exception ex)
            {
                Console.WriteLine($"Error while checking Datadog.Trace: {ex.Message}");
            }
        } 
    } 
}
