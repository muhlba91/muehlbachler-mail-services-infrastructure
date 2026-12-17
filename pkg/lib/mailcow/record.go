package mailcow

import (
	"fmt"

	"github.com/muhlba91/muehlbachler-mail-services-infrastructure/pkg/model/config/dns"
	mailConf "github.com/muhlba91/muehlbachler-mail-services-infrastructure/pkg/model/config/mail"
	"github.com/muhlba91/muehlbachler-mail-services-infrastructure/pkg/util/mail"
	"github.com/muhlba91/pulumi-shared-library/pkg/lib/google/dns/record"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// recordCNAME is a constant representing the CNAME DNS record type.
const recordCNAME = "CNAME"

// recordA is a constant representing the A DNS record type.
const recordA = "A"

// recordAAAA is a constant representing the AAAA DNS record type.
const recordAAAA = "AAAA"

// CreateDNSRecords creates DNS records for Mailcow based on the provided DNS configuration.
// ctx: The Pulumi context for resource creation.
// mailConfig: The mail configuration containing domain and record details.
// dnsConfig: The DNS configuration, providing the default project.
// ipv4: The public IPv4 address to create DNS records for.
// ipv6: The public IPv6 address to create DNS records for.
func CreateDNSRecords(
	ctx *pulumi.Context,
	mailConfig *mailConf.Config,
	dnsConfig *dns.Config,
	ipv4 pulumi.StringOutput,
	ipv6 pulumi.StringOutput,
) error {
	// main server A/AAAA records
	mainServer := mail.Mailname(*mailConfig.Main.Name)
	mainServerDomain, zoneID, project := mail.DNSCoreDetails(
		mailConfig.Main.ZoneID,
		mailConfig.Main.Project,
		mailConfig,
		dnsConfig,
	)

	_, v4Err := record.Create(ctx, &record.CreateOptions{
		Domain:     mainServer,
		ZoneID:     zoneID,
		RecordType: recordA,
		Records:    pulumi.StringArray([]pulumi.StringInput{ipv4}),
		Project:    &project,
	})
	if v4Err != nil {
		return v4Err
	}

	_, v6Err := record.Create(ctx, &record.CreateOptions{
		Domain:     mainServer,
		ZoneID:     zoneID,
		RecordType: recordAAAA,
		Records:    pulumi.StringArray([]pulumi.StringInput{ipv6}),
		Project:    &project,
	})
	if v6Err != nil {
		return v6Err
	}

	// main domain
	dnsErr := createDomainRecords(ctx, mailConfig, dnsConfig, mailConfig.Main, mainServerDomain, true)
	if dnsErr != nil {
		return dnsErr
	}

	// additional domains have a CNAME pointing to the main domain
	for _, domain := range mailConfig.Additional {
		drErr := createDomainRecords(ctx, mailConfig, dnsConfig, domain, mainServerDomain, false)
		if drErr != nil {
			return drErr
		}
	}

	return nil
}

// createDomainRecords creates necessary DNS records for a given mail domain.
// ctx: The Pulumi context for resource creation.
// mailConfig: The mail configuration.
// dnsConfig: The DNS configuration.
// domain: The mail domain configuration.
// primaryDomain: The primary domain to point records to.
// main: A boolean indicating if this is the main domain.
func createDomainRecords(
	ctx *pulumi.Context,
	mailConfig *mailConf.Config,
	dnsConfig *dns.Config,
	domain *dns.DomainConfig,
	primaryDomain pulumi.StringInput,
	main bool,
) error {
	records := pulumi.StringArray([]pulumi.StringInput{primaryDomain})
	_, zoneID, project := mail.DNSCoreDetails(domain.ZoneID, domain.Project, mailConfig, dnsConfig)

	// if this is not the main domain, create the 'mail' record
	if !main {
		_, mErr := record.Create(ctx, &record.CreateOptions{
			Domain:     fmt.Sprintf("mail.%s", *domain.Name),
			ZoneID:     zoneID,
			RecordType: recordCNAME,
			Records:    records,
			Project:    &project,
		})
		if mErr != nil {
			return mErr
		}
	}

	// create the necessary autodiscover, autoconfig, and mta-sts records
	_, aErr := record.Create(ctx, &record.CreateOptions{
		Domain:     fmt.Sprintf("autodiscover.%s", *domain.Name),
		ZoneID:     zoneID,
		RecordType: recordCNAME,
		Records:    records,
		Project:    &project,
	})
	if aErr != nil {
		return aErr
	}
	_, acErr := record.Create(ctx, &record.CreateOptions{
		Domain:     fmt.Sprintf("autoconfig.%s", *domain.Name),
		ZoneID:     zoneID,
		RecordType: recordCNAME,
		Records:    records,
		Project:    &project,
	})
	if acErr != nil {
		return acErr
	}
	_, mtaErr := record.Create(ctx, &record.CreateOptions{
		Domain:     fmt.Sprintf("mta-sts.%s", *domain.Name),
		ZoneID:     zoneID,
		RecordType: recordCNAME,
		Records:    records,
		Project:    &project,
	})
	return mtaErr
}
