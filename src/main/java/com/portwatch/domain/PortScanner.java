package com.portwatch.domain;

import java.util.List;

/** Porta de saída: varre o SO local e devolve as portas/conexões. */
public interface PortScanner {

    List<PortEntry> scan();

    /** Encerra o processo dono do PID. Retorna true se o SO confirmou o término. */
    boolean killProcess(long pid);
}
