import java.util.Set;
import java.util.stream.Collectors;
import java.util.stream.Stream;
import java.io.*;
import java.nio.file.*;
import java.nio.charset.*;

public class memfd_check {

    public static void main(String[] args) {

        String langDetectFilename = System.getenv("MEMFD_LANGUAGE_DETECT_FILENAME");
        String injectionEnabled = System.getenv("DD_INJECTION_ENABLED");

        if (!injectionEnabled.equals("tracer")) {
            System.out.println("missing-env");
            return;
        }

        long pid = ProcessHandle.current().pid();
        Path dir = Paths.get("/proc", String.format("%d", pid), "fd");
        for (File file : dir.toFile().listFiles()) {
            Path p = Path.of(file.getPath());
            if (!Files.isSymbolicLink(p)) {
                continue;
            }
            try {
                Path link = Files.readSymbolicLink(p);
                if (!link.toString().startsWith(langDetectFilename)) {
                    continue;
                }
            } catch (IOException e) {
                continue;
            }
            try {
                System.out.println(Files.readString(p, Charset.defaultCharset()));
                return;
            } catch (IOException e) {
                continue;
            }
        }

        System.out.println("memfd-file-not-found");
    }

}
