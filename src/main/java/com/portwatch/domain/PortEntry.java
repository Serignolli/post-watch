package com.portwatch.domain;

/**
 * Uma linha da varredura: uma porta em escuta ou conexão ativa,
 * já cruzada com o processo dono.
 */
public record PortEntry(
        String protocol,      // TCP, UDP, TCP6, UDP6
        String localAddress,  // ex.: 0.0.0.0 ou 127.0.0.1
        int localPort,
        String remoteAddress, // pode ser vazio (UDP/LISTENING)
        Integer remotePort,   // null quando não aplicável
        String state,         // LISTENING, ESTABLISHED, TIME_WAIT... ("" para UDP)
        Long pid,             // null se não identificável
        String processName,   // nome do executável dono do PID
        boolean exposed       // true quando escuta em 0.0.0.0 / :: (visível na rede)
) {
}
