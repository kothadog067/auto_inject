import java.util.HashMap;
import java.util.Map;

public class HelloWorld {
    private static String escapeJson(String text) {
        return text.replace("\\", "\\\\").replace("\"", "\\\"");
    }

    private static void printAsJson(Map<String, String> obj) {
        StringBuilder json = new StringBuilder();
        json.append("{\n");

        int count = 0;
        int size = obj.size();

        for (Map.Entry<String, String> entry: obj.entrySet()) {
            json.append("  \"")
                .append(escapeJson(entry.getKey()))
                .append("\": \"")
                .append(escapeJson(entry.getValue()))
                .append("\"");

            if (++count < size) { json.append(','); }
            json.append("\n");
        }

        json.append('}');

        System.out.println(json.toString());
    }

    public static void main(String[] args) {
        Map<String, String> env = new HashMap<>(System.getenv());
        try {
            // Attempt to detect if Datadog Tracer is loaded by the javaagent
            Class<?> tracerClass = Class.forName("datadog.trace.api.GlobalTracer");

            env.put("datadog_tracer", "loaded");

            try {
                // Try to get the version, if available
                Class<?> versionClass = Class.forName("datadog.trace.api.Version");
                String version = (String) versionClass.getDeclaredField("VERSION").get(null);

                env.put("datadog_tracer_version", version);
            } catch (ClassNotFoundException e) {}

        } catch (ClassNotFoundException e) {
            env.put("datadog_tracer", "missing");
        } catch (Exception e) {
            env.put("error", e.getMessage());
        }

        printAsJson(env);
    }
}
