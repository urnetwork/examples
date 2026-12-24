import java.io.IOException;
import java.net.*;
import java.util.List;
import javax.net.SocketFactory;
import org.apache.hc.client5.http.DnsResolver;
import org.apache.hc.client5.http.SchemePortResolver;
import org.apache.hc.client5.http.classic.methods.HttpGet;
import org.apache.hc.client5.http.config.ConnectionConfig;
import org.apache.hc.client5.http.impl.classic.HttpClients;
import org.apache.hc.client5.http.impl.io.DefaultHttpClientConnectionOperator;
import org.apache.hc.client5.http.impl.io.PoolingHttpClientConnectionManagerBuilder;
import org.apache.hc.client5.http.io.HttpClientConnectionOperator;
import org.apache.hc.client5.http.ssl.TlsSocketStrategy;
import org.apache.hc.core5.http.config.RegistryBuilder;
import org.apache.hc.core5.http.io.entity.EntityUtils;
import org.apache.hc.core5.util.Timeout;

/** Apache HttpClient 5.6 over a socket factory: the connection operator makes every socket. */
public final class ApacheExample {
    public static void get(SocketFactory factory, String url) throws IOException {
        // Names stay unresolved, so a socket that isn't the factory's could not connect.
        DnsResolver dns = new DnsResolver() {
            @Override public List<InetSocketAddress> resolve(String host, int port) {return List.of(InetSocketAddress.createUnresolved(host, port));}
            @Override public InetAddress[] resolve(String host) throws UnknownHostException {throw new UnknownHostException(host);}
            @Override public String resolveCanonicalHostname(String host) {return host;}
        };
        var builder = new PoolingHttpClientConnectionManagerBuilder() {
            @Override protected HttpClientConnectionOperator createConnectionOperator(SchemePortResolver ports, DnsResolver names, TlsSocketStrategy tls) {
                return new DefaultHttpClientConnectionOperator(proxy -> factory.createSocket(), ports, names,
                    RegistryBuilder.<TlsSocketStrategy>create().register("https", tls).build());
            }
        };
        builder.setDnsResolver(dns);
        builder.setDefaultConnectionConfig(ConnectionConfig.custom().setConnectTimeout(Timeout.ofSeconds(30)).setSocketTimeout(Timeout.ofSeconds(30)).build());
        try (var client = HttpClients.custom().setConnectionManager(builder.build()).build()) {
            client.execute(new HttpGet(url), response -> {System.out.println(response.getCode()); System.out.println(EntityUtils.toString(response.getEntity())); return null;});
        }
    }
}
