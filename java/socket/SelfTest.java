import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.util.List;
import javax.net.SocketFactory;

/**
 * Each HTTP client must take its socket from the factory and give it the unresolved name, and
 * the factory's socket must not open a kernel socket for an option. No Device, no network.
 */
final class SelfTest {
    interface Get { void get(SocketFactory factory, String url) throws Exception; }

    static void run() throws Exception {
        // An option java.net.Socket doesn't know shows whether the call reaches it.
        try (Socket socket = new UrSocketFactory(null).createSocket()) {socket.setOption(new Unknown(), 1);}
        for (String name : List.of("okhttp", "retrofit", "apache")) check(name, (factory, url) -> Main.get(name, factory, url));
        System.out.println("socket factory self-test passed");
    }

    private record Unknown(String name) implements SocketOption<Integer> {
        Unknown() { this("UNKNOWN"); }
        @Override public Class<Integer> type() { return Integer.class; }
    }

    private static void check(String name, Get client) throws Exception {
        try (ServerSocket server = new ServerSocket(0, 1, InetAddress.getLoopbackAddress())) {
            Thread answer = new Thread(() -> answer(server));
            answer.setDaemon(true);
            answer.start();
            StringBuilder asked = new StringBuilder();
            PrintStream out = System.out;
            ByteArrayOutputStream printed = new ByteArrayOutputStream();
            System.setOut(new PrintStream(printed, true, StandardCharsets.UTF_8));
            try { client.get(new Loopback(server, asked), "http://name.invalid/"); }
            finally { System.setOut(out); }
            if (!asked.toString().equals("name.invalid:80")) throw new IllegalStateException(name + ": the factory's socket was asked for \"" + asked + "\"");
            if (!printed.toString(StandardCharsets.UTF_8).contains("hello")) throw new IllegalStateException(name + ": no answer");
        }
    }

    private static void answer(ServerSocket server) {
        try (Socket socket = server.accept()) {
            BufferedReader request = new BufferedReader(new InputStreamReader(socket.getInputStream(), StandardCharsets.US_ASCII));
            for (String line = request.readLine(); line != null && !line.isEmpty(); line = request.readLine()) { }
            socket.getOutputStream().write("HTTP/1.1 200 OK\r\nContent-Length: 5\r\nConnection: close\r\n\r\nhello".getBytes(StandardCharsets.US_ASCII));
        } catch (IOException closed) { /* the check fails on its own */ }
    }

    /** Connects every socket to the server above and notes the address the client asked for. */
    private static final class Loopback extends SocketFactory {
        private final ServerSocket server;
        private final StringBuilder asked;
        Loopback(ServerSocket server, StringBuilder asked) { this.server = server; this.asked = asked; }
        @Override public Socket createSocket() {
            return new Socket() {
                @Override public void connect(SocketAddress address, int timeoutMillis) throws IOException {
                    InetSocketAddress target = (InetSocketAddress) address;
                    asked.append(target.getHostString()).append(':').append(target.getPort());
                    super.connect(server.getLocalSocketAddress(), timeoutMillis);
                }
            };
        }
        @Override public Socket createSocket(String host, int port) { throw new UnsupportedOperationException(); }
        @Override public Socket createSocket(InetAddress host, int port) { throw new UnsupportedOperationException(); }
        @Override public Socket createSocket(String host, int port, InetAddress local, int localPort) { throw new UnsupportedOperationException(); }
        @Override public Socket createSocket(InetAddress host, int port, InetAddress local, int localPort) { throw new UnsupportedOperationException(); }
    }
}
