// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	auditkafka "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/auditkafka"
	auditwebhook "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/auditwebhook"
	iamaccesskey "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamaccesskey"
	iamgroup "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamgroup"
	iamgroupmembership "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamgroupmembership"
	iamgrouppolicy "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamgrouppolicy"
	iamgrouppolicyattachment "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamgrouppolicyattachment"
	iamgroupuserattachment "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamgroupuserattachment"
	iamidentityproviderldap "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamidentityproviderldap"
	iamidentityprovideropenid "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamidentityprovideropenid"
	iamidentityproviderplugin "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamidentityproviderplugin"
	iamidentityprovidertls "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamidentityprovidertls"
	iamldapgrouppolicyattachment "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamldapgrouppolicyattachment"
	iamldapuserpolicyattachment "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamldapuserpolicyattachment"
	iampolicy "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iampolicy"
	iamserviceaccount "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamserviceaccount"
	iamuser "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamuser"
	iamusergroupmembership "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamusergroupmembership"
	iamuserpolicyattachment "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/iamuserpolicyattachment"
	ilmpolicy "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/ilmpolicy"
	ilmtier "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/ilmtier"
	kmskey "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/kmskey"
	lambdawebhook "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/lambdawebhook"
	loggerwebhook "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/loggerwebhook"
	notifyamqp "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifyamqp"
	notifyelasticsearch "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifyelasticsearch"
	notifykafka "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifykafka"
	notifymqtt "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifymqtt"
	notifymysql "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifymysql"
	notifynats "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifynats"
	notifynsq "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifynsq"
	notifypostgresql "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifypostgresql"
	notifyredis "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifyredis"
	notifywebhook "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/notifywebhook"
	prometheusbearertoken "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/prometheusbearertoken"
	s3bucket "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucket"
	s3bucketanonymousaccess "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketanonymousaccess"
	s3bucketcors "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketcors"
	s3bucketlifecycle "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketlifecycle"
	s3bucketnotification "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketnotification"
	s3bucketobjectlockconfiguration "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketobjectlockconfiguration"
	s3bucketpolicy "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketpolicy"
	s3bucketquota "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketquota"
	s3bucketreplication "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketreplication"
	s3bucketretention "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketretention"
	s3bucketserversideencryption "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketserversideencryption"
	s3buckettags "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3buckettags"
	s3bucketversioning "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3bucketversioning"
	s3object "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3object"
	s3objectlegalhold "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3objectlegalhold"
	s3objectretention "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3objectretention"
	s3objecttags "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/s3objecttags"
	serverconfig "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfig"
	serverconfigapi "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigapi"
	serverconfigbatch "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigbatch"
	serverconfigbrowser "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigbrowser"
	serverconfigcompression "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigcompression"
	serverconfigdrive "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigdrive"
	serverconfigetcd "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigetcd"
	serverconfigheal "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigheal"
	serverconfigilm "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigilm"
	serverconfigpolicyplugin "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigpolicyplugin"
	serverconfigregion "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigregion"
	serverconfigscanner "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigscanner"
	serverconfigsite "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigsite"
	serverconfigstorageclass "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/serverconfigstorageclass"
	sitereplication "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/minio/sitereplication"
	providerconfig "github.com/STASiAN/crossplane-provider-minio/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		auditkafka.Setup,
		auditwebhook.Setup,
		iamaccesskey.Setup,
		iamgroup.Setup,
		iamgroupmembership.Setup,
		iamgrouppolicy.Setup,
		iamgrouppolicyattachment.Setup,
		iamgroupuserattachment.Setup,
		iamidentityproviderldap.Setup,
		iamidentityprovideropenid.Setup,
		iamidentityproviderplugin.Setup,
		iamidentityprovidertls.Setup,
		iamldapgrouppolicyattachment.Setup,
		iamldapuserpolicyattachment.Setup,
		iampolicy.Setup,
		iamserviceaccount.Setup,
		iamuser.Setup,
		iamusergroupmembership.Setup,
		iamuserpolicyattachment.Setup,
		ilmpolicy.Setup,
		ilmtier.Setup,
		kmskey.Setup,
		lambdawebhook.Setup,
		loggerwebhook.Setup,
		notifyamqp.Setup,
		notifyelasticsearch.Setup,
		notifykafka.Setup,
		notifymqtt.Setup,
		notifymysql.Setup,
		notifynats.Setup,
		notifynsq.Setup,
		notifypostgresql.Setup,
		notifyredis.Setup,
		notifywebhook.Setup,
		prometheusbearertoken.Setup,
		s3bucket.Setup,
		s3bucketanonymousaccess.Setup,
		s3bucketcors.Setup,
		s3bucketlifecycle.Setup,
		s3bucketnotification.Setup,
		s3bucketobjectlockconfiguration.Setup,
		s3bucketpolicy.Setup,
		s3bucketquota.Setup,
		s3bucketreplication.Setup,
		s3bucketretention.Setup,
		s3bucketserversideencryption.Setup,
		s3buckettags.Setup,
		s3bucketversioning.Setup,
		s3object.Setup,
		s3objectlegalhold.Setup,
		s3objectretention.Setup,
		s3objecttags.Setup,
		serverconfig.Setup,
		serverconfigapi.Setup,
		serverconfigbatch.Setup,
		serverconfigbrowser.Setup,
		serverconfigcompression.Setup,
		serverconfigdrive.Setup,
		serverconfigetcd.Setup,
		serverconfigheal.Setup,
		serverconfigilm.Setup,
		serverconfigpolicyplugin.Setup,
		serverconfigregion.Setup,
		serverconfigscanner.Setup,
		serverconfigsite.Setup,
		serverconfigstorageclass.Setup,
		sitereplication.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		auditkafka.SetupGated,
		auditwebhook.SetupGated,
		iamaccesskey.SetupGated,
		iamgroup.SetupGated,
		iamgroupmembership.SetupGated,
		iamgrouppolicy.SetupGated,
		iamgrouppolicyattachment.SetupGated,
		iamgroupuserattachment.SetupGated,
		iamidentityproviderldap.SetupGated,
		iamidentityprovideropenid.SetupGated,
		iamidentityproviderplugin.SetupGated,
		iamidentityprovidertls.SetupGated,
		iamldapgrouppolicyattachment.SetupGated,
		iamldapuserpolicyattachment.SetupGated,
		iampolicy.SetupGated,
		iamserviceaccount.SetupGated,
		iamuser.SetupGated,
		iamusergroupmembership.SetupGated,
		iamuserpolicyattachment.SetupGated,
		ilmpolicy.SetupGated,
		ilmtier.SetupGated,
		kmskey.SetupGated,
		lambdawebhook.SetupGated,
		loggerwebhook.SetupGated,
		notifyamqp.SetupGated,
		notifyelasticsearch.SetupGated,
		notifykafka.SetupGated,
		notifymqtt.SetupGated,
		notifymysql.SetupGated,
		notifynats.SetupGated,
		notifynsq.SetupGated,
		notifypostgresql.SetupGated,
		notifyredis.SetupGated,
		notifywebhook.SetupGated,
		prometheusbearertoken.SetupGated,
		s3bucket.SetupGated,
		s3bucketanonymousaccess.SetupGated,
		s3bucketcors.SetupGated,
		s3bucketlifecycle.SetupGated,
		s3bucketnotification.SetupGated,
		s3bucketobjectlockconfiguration.SetupGated,
		s3bucketpolicy.SetupGated,
		s3bucketquota.SetupGated,
		s3bucketreplication.SetupGated,
		s3bucketretention.SetupGated,
		s3bucketserversideencryption.SetupGated,
		s3buckettags.SetupGated,
		s3bucketversioning.SetupGated,
		s3object.SetupGated,
		s3objectlegalhold.SetupGated,
		s3objectretention.SetupGated,
		s3objecttags.SetupGated,
		serverconfig.SetupGated,
		serverconfigapi.SetupGated,
		serverconfigbatch.SetupGated,
		serverconfigbrowser.SetupGated,
		serverconfigcompression.SetupGated,
		serverconfigdrive.SetupGated,
		serverconfigetcd.SetupGated,
		serverconfigheal.SetupGated,
		serverconfigilm.SetupGated,
		serverconfigpolicyplugin.SetupGated,
		serverconfigregion.SetupGated,
		serverconfigscanner.SetupGated,
		serverconfigsite.SetupGated,
		serverconfigstorageclass.SetupGated,
		sitereplication.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		auditkafka.SetupWebhookWithManager,
		auditwebhook.SetupWebhookWithManager,
		iamaccesskey.SetupWebhookWithManager,
		iamgroup.SetupWebhookWithManager,
		iamgroupmembership.SetupWebhookWithManager,
		iamgrouppolicy.SetupWebhookWithManager,
		iamgrouppolicyattachment.SetupWebhookWithManager,
		iamgroupuserattachment.SetupWebhookWithManager,
		iamidentityproviderldap.SetupWebhookWithManager,
		iamidentityprovideropenid.SetupWebhookWithManager,
		iamidentityproviderplugin.SetupWebhookWithManager,
		iamidentityprovidertls.SetupWebhookWithManager,
		iamldapgrouppolicyattachment.SetupWebhookWithManager,
		iamldapuserpolicyattachment.SetupWebhookWithManager,
		iampolicy.SetupWebhookWithManager,
		iamserviceaccount.SetupWebhookWithManager,
		iamuser.SetupWebhookWithManager,
		iamusergroupmembership.SetupWebhookWithManager,
		iamuserpolicyattachment.SetupWebhookWithManager,
		ilmpolicy.SetupWebhookWithManager,
		ilmtier.SetupWebhookWithManager,
		kmskey.SetupWebhookWithManager,
		lambdawebhook.SetupWebhookWithManager,
		loggerwebhook.SetupWebhookWithManager,
		notifyamqp.SetupWebhookWithManager,
		notifyelasticsearch.SetupWebhookWithManager,
		notifykafka.SetupWebhookWithManager,
		notifymqtt.SetupWebhookWithManager,
		notifymysql.SetupWebhookWithManager,
		notifynats.SetupWebhookWithManager,
		notifynsq.SetupWebhookWithManager,
		notifypostgresql.SetupWebhookWithManager,
		notifyredis.SetupWebhookWithManager,
		notifywebhook.SetupWebhookWithManager,
		prometheusbearertoken.SetupWebhookWithManager,
		s3bucket.SetupWebhookWithManager,
		s3bucketanonymousaccess.SetupWebhookWithManager,
		s3bucketcors.SetupWebhookWithManager,
		s3bucketlifecycle.SetupWebhookWithManager,
		s3bucketnotification.SetupWebhookWithManager,
		s3bucketobjectlockconfiguration.SetupWebhookWithManager,
		s3bucketpolicy.SetupWebhookWithManager,
		s3bucketquota.SetupWebhookWithManager,
		s3bucketreplication.SetupWebhookWithManager,
		s3bucketretention.SetupWebhookWithManager,
		s3bucketserversideencryption.SetupWebhookWithManager,
		s3buckettags.SetupWebhookWithManager,
		s3bucketversioning.SetupWebhookWithManager,
		s3object.SetupWebhookWithManager,
		s3objectlegalhold.SetupWebhookWithManager,
		s3objectretention.SetupWebhookWithManager,
		s3objecttags.SetupWebhookWithManager,
		serverconfig.SetupWebhookWithManager,
		serverconfigapi.SetupWebhookWithManager,
		serverconfigbatch.SetupWebhookWithManager,
		serverconfigbrowser.SetupWebhookWithManager,
		serverconfigcompression.SetupWebhookWithManager,
		serverconfigdrive.SetupWebhookWithManager,
		serverconfigetcd.SetupWebhookWithManager,
		serverconfigheal.SetupWebhookWithManager,
		serverconfigilm.SetupWebhookWithManager,
		serverconfigpolicyplugin.SetupWebhookWithManager,
		serverconfigregion.SetupWebhookWithManager,
		serverconfigscanner.SetupWebhookWithManager,
		serverconfigsite.SetupWebhookWithManager,
		serverconfigstorageclass.SetupWebhookWithManager,
		sitereplication.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
