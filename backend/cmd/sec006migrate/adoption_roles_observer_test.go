package main

import (
	"context"
	"testing"
)

func TestSEC006RoleObserverRejectsMissingTransaction(
	t *testing.T,
) {
	inventory, err := observeSEC006RoleInventoryTx(
		context.Background(),
		nil,
	)

	if err == nil {
		t.Fatal("transaccion ausente aceptada")
	}

	if inventory.Complete {
		t.Fatal("inventario incompleto certificado")
	}

	issues := reviewSEC006RoleContract(inventory)

	if len(issues) == 0 {
		t.Fatal("inventario vacio aceptado")
	}
}

func TestSEC006RoleObserverRejectsMissingContext(
	t *testing.T,
) {
	inventory, err := observeSEC006RoleInventoryTx(
		nil,
		nil,
	)

	if err == nil || inventory.Complete {
		t.Fatal("contexto ausente aceptado")
	}
}
