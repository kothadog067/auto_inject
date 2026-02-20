using System;
using System.Collections.Generic;
using System.Linq;
using System.Text;
using System.Threading.Tasks;

namespace HelloWorld_framework
{
    internal class Program
    {
        private static string EscapeJson(string text)
        {
            return text.Replace("\\", "\\\\").Replace("\"", "\\\"");
        }

        private static void PrintAsJson(Dictionary<string, string> obj)
        {
            var json = new StringBuilder();
            json.AppendLine("{");

            int count = 0;
            int size = obj.Count;

            foreach (var entry in obj)
            {
                json.Append($"  \"{EscapeJson(entry.Key)}\": \"{EscapeJson(entry.Value)}\"");
                if (++count < size) json.Append(',');
                json.AppendLine();
            }

            json.Append('}');
            Console.WriteLine(json.ToString());
        }

        static void Main(string[] args)
        {
            var env = new Dictionary<string, string>();

            // Copy environment variables
            foreach (System.Collections.DictionaryEntry entry in Environment.GetEnvironmentVariables())
            {
                env[entry.Key.ToString()] = entry.Value?.ToString() ?? "";
            }

            try
            {
                var assembly = System.Reflection.Assembly.Load("Datadog.Trace");
                env["datadog_tracer"] = "loaded";

                try
                {
                    var tracerType = assembly.GetType("Datadog.Trace.Tracer");
                    var versionProperty = tracerType?.GetProperty("TracerVersion");
                    if (versionProperty != null)
                    {
                        env["datadog_tracer_version"] = versionProperty.GetValue(null)?.ToString() ?? "unknown";
                    }
                }
                catch (Exception)
                {
                    // Version info unavailable
                }
            }
            catch (Exception)
            {
                env["datadog_tracer"] = "missing";
            }

            PrintAsJson(env);

        }
    }
}
