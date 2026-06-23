package com.portwatch.adapter;

import com.portwatch.domain.PortEntry;
import com.portwatch.domain.PortScanner;

import java.util.ArrayList;
import java.util.List;

/**
 * macOS: usa "lsof -i -P -n -F" para listar sockets com PID e nome.
 * Como o lsof não traz estado de forma uniforme para todos os casos,
 * usamos o formato padrão (não -F) que é mais fácil de ler:
 *   COMMAND PID USER FD TYPE DEVICE SIZE/OFF NODE NAME
 *   node    812 gabe 23u IPv4 ...        TCP 127.0.0.1:3000 (LISTEN)
 */
public class MacPortScanner implements PortScanner {

    @Override
    public List<PortEntry> scan() {
        List<PortEntry> result = new ArrayList<>();
        List<String> lines = CommandRunner.run("lsof", "-i", "-P", "-n");

        for (String line : lines) {
            if (line.startsWith("COMMAND") || line.isBlank()) {
                continue;
            }
            String[] cols = line.trim().split("\\s+");
            if (cols.length < 9) {
                continue;
            }
            String name = cols[0];
            Long pid = parseLong(cols[1]);
            String proto = cols[7].toUpperCase();   // TCP / UDP
            String nameCol = cols[8];               // host:port ou host:port->host:port

            String localPart = nameCol;
            String remotePart = "";
            int arrow = nameCol.indexOf("->");
            if (arrow >= 0) {
                localPart = nameCol.substring(0, arrow);
                remotePart = nameCol.substring(arrow + 2);
            }

            String state = "";
            if (cols.length >= 10 && cols[9].startsWith("(")) {
                state = cols[9].replace("(", "").replace(")", "");
            }

            String[] local = splitHostPort(localPart);
            String[] remote = splitHostPort(remotePart);

            result.add(new PortEntry(
                    proto,
                    local[0],
                    parseInt(local[1]),
                    remote[0],
                    parseIntOrNull(remote[1]),
                    state,
                    pid,
                    name,
                    isExposed(local[0])
            ));
        }
        return result;
    }

    @Override
    public boolean killProcess(long pid) {
        return CommandRunner.runForExit("kill", "-9", String.valueOf(pid)) == 0;
    }

    private static String[] splitHostPort(String hostPort) {
        if (hostPort == null || hostPort.isBlank()) {
            return new String[]{"", ""};
        }
        int idx = hostPort.lastIndexOf(':');
        if (idx < 0) {
            return new String[]{hostPort, ""};
        }
        String host = hostPort.substring(0, idx).replace("[", "").replace("]", "");
        return new String[]{host, hostPort.substring(idx + 1)};
    }

    private static boolean isExposed(String host) {
        return host.equals("0.0.0.0") || host.equals("*") || host.equals("::") || host.isBlank();
    }

    private static Long parseLong(String s) {
        try {
            return Long.parseLong(s.trim());
        } catch (Exception e) {
            return null;
        }
    }

    private static int parseInt(String s) {
        try {
            return Integer.parseInt(s.trim());
        } catch (Exception e) {
            return -1;
        }
    }

    private static Integer parseIntOrNull(String s) {
        try {
            return Integer.parseInt(s.trim());
        } catch (Exception e) {
            return null;
        }
    }
}
