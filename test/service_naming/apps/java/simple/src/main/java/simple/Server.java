package simple;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpHandler;
import com.sun.net.httpserver.HttpServer;
import datadog.trace.api.Trace;
import java.io.IOException;
import java.net.InetSocketAddress;

public class Server {
    public static void main(String[] args) throws Exception {
        HttpServer server = HttpServer.create(new InetSocketAddress(8080), 0);
        server.createContext("/payment-service/", new HttpHandler() {
            @Override
            @Trace
            public void handle(HttpExchange exchange) throws IOException {
                System.out.println("Received a new request");
                exchange.sendResponseHeaders(200,-1);
            }
        });
        server.setExecutor(null); // creates a default executor
        server.start();
    }
}
