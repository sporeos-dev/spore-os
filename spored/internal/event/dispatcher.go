package event

import (
	"spored/internal/base"
	app_event "spored/internal/event/app"
	hint_event "spored/internal/event/hint"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	node_event "spored/internal/event/node"
	registry_event "spored/internal/event/registry"
	role_event "spored/internal/event/role"
	sync_event "spored/internal/event/sync"
	witness_event "spored/internal/event/witness"
)

type Dispatcher struct {
	AppEntry              *EmptyEvent[app_event.IAppEntryHandler]
	AppExit               *EmptyEvent[app_event.IAppExitHandler]
	BeforeMessage         *EmptyEvent[message_event.IBeforeMessageHandler]
	Broadcast             *ComplexEvent[message_event.IBroadcastHandler, message_event.IBroadcastContext]
	Guard                 *ComplexEvent[message_event.IGuardHandler, message_event.IGuardContext]
	Hint                  *SimpleEvent[hint_event.IHintHandler, hint_event.IHintContext]
	ManifestAnnouncement  *SimpleEvent[manifest_event.IManifestAnnouncementHandler, manifest_event.IManifestAnnouncementContext]
	ManifestWithdrawal    *SimpleEvent[manifest_event.IManifestWithdrawalHandler, manifest_event.IManifestWithdrawalContext]
	Message               *SimpleEvent[message_event.IMessageHandler, message_event.IMessageContext]
	Mutate                *ComplexEvent[message_event.IMutateHandler, message_event.IMutateContext]
	NodeConnection        *IdentityEvent[node_event.INodeConnectionHandler]
	NodeConnectionFailure *IdentityEvent[node_event.INodeConnectionFailureHandler]
	NodeDisconnection     *IdentityEvent[node_event.INodeDisconnectionHandler]
	NodeInstallation      *SimpleEvent[node_event.INodeInstallationHandler, node_event.INodeInstallationContext]
	NodeReady             *IdentityEvent[node_event.INodeReadyHandler]
	NodeUninstallation    *IdentityEvent[node_event.INodeUninstallationHandler]
	RegistryAnnouncement  *SimpleEvent[registry_event.IRegistryAnnouncementHandler, registry_event.IRegistryContext]
	RegistryWithdrawal    *SimpleEvent[registry_event.IRegistryWithdrawalHandler, registry_event.IRegistryContext]
	Request               *ComplexEvent[message_event.IRequestHandler, message_event.IRequestContext]
	Response              *ComplexEvent[message_event.IResponseHandler, message_event.IResponseContext]
	Stream                *SimpleEvent[role_event.IStreamHandler, role_event.IStreamContext]
	SynchronizedRequest   *SimpleEvent[sync_event.ISynchronizedRequestHandler, sync_event.ISynchronizedRequestContext]
	Watch                 *ComplexEvent[message_event.IWatchHandler, message_event.IWatchContext]
	Witness               *SimpleEvent[witness_event.IWitnessHandler, witness_event.IWitnessContext]
}

func New() *Dispatcher {
	return &Dispatcher{
		AppEntry: Empty(
			func(sub app_event.IAppEntryHandler) {
				sub.OnAppEntry()
			},
		),
		AppExit: Empty(
			func(sub app_event.IAppExitHandler) {
				sub.OnAppExit()
			},
		),
		BeforeMessage: Empty(
			func(sub message_event.IBeforeMessageHandler) {
				sub.OnBeforeMessage()
			},
		),
		Broadcast: Complex(
			func(sub message_event.IBroadcastHandler, ctx message_event.IBroadcastContext) {
				sub.OnBroadcast(ctx)
			},
			func(sub message_event.IBroadcastHandler) []string {
				return sub.Ids()
			},
			func(ctx message_event.IBroadcastContext) string {
				return ctx.Destination()
			},
		),
		Guard: Complex(
			func(sub message_event.IGuardHandler, ctx message_event.IGuardContext) {
				sub.OnGuard(ctx)
			},
			func(sub message_event.IGuardHandler) []string {
				return sub.Ids()
			},
			func(ctx message_event.IGuardContext) string {
				return ctx.Destination()
			},
		),
		Hint: Simple(
			func(sub hint_event.IHintHandler, ctx hint_event.IHintContext) {
				sub.OnHint(ctx)
			},
		),
		ManifestAnnouncement: Simple(
			func(sub manifest_event.IManifestAnnouncementHandler, ctx manifest_event.IManifestAnnouncementContext) {
				sub.OnManifestAnnouncement(ctx)
			},
		),
		ManifestWithdrawal: Simple(
			func(sub manifest_event.IManifestWithdrawalHandler, ctx manifest_event.IManifestWithdrawalContext) {
				sub.OnManifestWithdrawal(ctx)
			},
		),
		Message: Simple(
			func(sub message_event.IMessageHandler, ctx message_event.IMessageContext) {
				sub.OnMessage(ctx)
			},
		),
		Mutate: Complex(
			func(sub message_event.IMutateHandler, ctx message_event.IMutateContext) {
				sub.OnMutate(ctx)
			},
			func(sub message_event.IMutateHandler) []string {
				return sub.Ids()
			},
			func(ctx message_event.IMutateContext) string {
				return ctx.Destination()
			},
		),
		NodeConnection: Identity(
			func(sub node_event.INodeConnectionHandler, id string) {
				sub.OnNodeConnection(id)
			},
		),
		NodeReady: Identity(
			func(sub node_event.INodeReadyHandler, id string) {
				sub.OnNodeReady(id)
			},
		),
		NodeConnectionFailure: Identity(
			func(sub node_event.INodeConnectionFailureHandler, id string) {
				sub.OnNodeConnectionFailure(id)
			},
		),
		NodeDisconnection: Identity(
			func(sub node_event.INodeDisconnectionHandler, id string) {
				sub.OnNodeDisconnection(id)
			},
		),
		NodeInstallation: Simple(
			func(sub node_event.INodeInstallationHandler, ctx node_event.INodeInstallationContext) {
				sub.OnNodeInstallation(ctx)
			},
		),
		NodeUninstallation: Identity(
			func(sub node_event.INodeUninstallationHandler, id string) {
				sub.OnNodeUninstallation(id)
			},
		),
		RegistryAnnouncement: Simple(
			func(sub registry_event.IRegistryAnnouncementHandler, ctx registry_event.IRegistryContext) {
				sub.OnRegistryAnnouncement(ctx)
			},
		),
		RegistryWithdrawal: Simple(
			func(sub registry_event.IRegistryWithdrawalHandler, ctx registry_event.IRegistryContext) {
				sub.OnRegistryWithdrawal(ctx)
			},
		),
		Request: Complex(
			func(sub message_event.IRequestHandler, ctx message_event.IRequestContext) {
				sub.OnRequest(ctx)
			},
			func(sub message_event.IRequestHandler) []string {
				return sub.Api()
			},
			func(ctx message_event.IRequestContext) string {
				return ctx.Command()
			},
		),
		Response: Complex(
			func(sub message_event.IResponseHandler, ctx message_event.IResponseContext) {
				sub.OnResponse(ctx)
			},
			func(sub message_event.IResponseHandler) []string {
				return sub.Ids()
			},
			func(ctx message_event.IResponseContext) string {
				return ctx.Destination()
			},
		),
		Stream: Simple(
			func(sub role_event.IStreamHandler, ctx role_event.IStreamContext) {
				sub.OnStream(ctx)
			},
		),
		SynchronizedRequest: Simple(
			func(sub sync_event.ISynchronizedRequestHandler, ctx sync_event.ISynchronizedRequestContext) {
				sub.OnSynchronizedRequest(ctx)
			},
		),
		Watch: Complex(
			func(sub message_event.IWatchHandler, ctx message_event.IWatchContext) {
				sub.OnWatch(ctx)
			},
			func(sub message_event.IWatchHandler) []string {
				return sub.Ids()
			},
			func(ctx message_event.IWatchContext) string {
				return ctx.Destination()
			},
		),
		Witness: Simple(
			func(sub witness_event.IWitnessHandler, ctx witness_event.IWitnessContext) {
				sub.OnWitness(ctx)
			},
		),
	}
}

func (d *Dispatcher) Sub(base base.IBase) {
	d.AppEntry.Sub(base)
	d.AppExit.Sub(base)
	d.BeforeMessage.Sub(base)
	d.Broadcast.Sub(base)
	d.Guard.Sub(base)
	d.Hint.Sub(base)
	d.ManifestAnnouncement.Sub(base)
	d.ManifestWithdrawal.Sub(base)
	d.Message.Sub(base)
	d.Mutate.Sub(base)
	d.NodeConnection.Sub(base)
	d.NodeConnectionFailure.Sub(base)
	d.NodeDisconnection.Sub(base)
	d.NodeInstallation.Sub(base)
	d.NodeReady.Sub(base)
	d.NodeUninstallation.Sub(base)
	d.RegistryAnnouncement.Sub(base)
	d.RegistryWithdrawal.Sub(base)
	d.Request.Sub(base)
	d.Response.Sub(base)
	d.Stream.Sub(base)
	d.SynchronizedRequest.Sub(base)
	d.Watch.Sub(base)
	d.Witness.Sub(base)
}

func (d *Dispatcher) Unsub(base base.IBase) {
	d.AppEntry.Unsub(base)
	d.AppExit.Unsub(base)
	d.BeforeMessage.Unsub(base)
	d.Broadcast.Unsub(base)
	d.Guard.Unsub(base)
	d.Hint.Unsub(base)
	d.ManifestAnnouncement.Unsub(base)
	d.ManifestWithdrawal.Unsub(base)
	d.Message.Unsub(base)
	d.Mutate.Unsub(base)
	d.NodeConnection.Unsub(base)
	d.NodeConnectionFailure.Unsub(base)
	d.NodeDisconnection.Unsub(base)
	d.NodeInstallation.Unsub(base)
	d.NodeReady.Unsub(base)
	d.NodeUninstallation.Unsub(base)
	d.RegistryAnnouncement.Unsub(base)
	d.RegistryWithdrawal.Unsub(base)
	d.Request.Unsub(base)
	d.Response.Unsub(base)
	d.Stream.Unsub(base)
	d.SynchronizedRequest.Unsub(base)
	d.Watch.Unsub(base)
	d.Witness.Unsub(base)
}
