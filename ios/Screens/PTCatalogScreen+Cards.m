#import "PTCatalogScreen+Cards.h"
#import "PTState.h"
#import "PTInstaller.h"
#import "PTNotifications.h"
#import "DPNotice.h"
#import "DPProvision.h"
#import "PTFormat.h"
#import "PTTheme.h"

static NSString *const kSelfUpdate = @"self-update", *const kExpiry = @"expiry", *const kQueue = @"queue", *const kNotify = @"notify";

// the notice's memory lives as long as the app (DPNotice: dismissals are per launch)
static DPNotice *Notice(void) {
    static DPNotice *n;
    static dispatch_once_t once;
    dispatch_once(&once, ^{ n = [DPNotice new]; });
    return n;
}

static NSDate *OwnExpiry(void) {
    static NSDate *d;
    static dispatch_once_t once;
    dispatch_once(&once, ^{ d = [DPProvision expirationOfEmbeddedProfile]; });
    return d;
}

static DPRelease *OwnUpdate(void) {
    DPUpdateCheck *c = PTState.shared.selfCheck;
    return c.state == DPUpdateAvailable ? c.published : nil;
}

@implementation PTCatalogScreen (Cards)

- (NSArray *)cards {
    NSMutableArray *cards = [NSMutableArray array];
    PTInstaller *installer = PTInstaller.shared;
    if (installer.queueRunning) [cards addObject:kQueue];
    switch ([Notice() noticeFor:OwnUpdate() expiry:OwnExpiry() now:[NSDate date] busy:installer.queueRunning]) {
        case DPNoticeUpdate: [cards addObject:kSelfUpdate]; break;
        case DPNoticeExpiry: [cards addObject:kExpiry]; break;
        case DPNoticeNone: break;
    }
    PTState *s = PTState.shared;
    if (s.link == PTLinkLive && s.catalog.apps.count && PTNotifications.shared.shouldOffer) [cards addObject:kNotify];
    return cards;
}

- (void)fillCard:(PTCardCell *)cell with:(NSString *)card {
    __weak PTCatalogScreen *me = self;
    if ([card isEqualToString:kSelfUpdate]) {
        DPRelease *r = OwnUpdate();
        NSString *text = [NSString stringWithFormat:@"Version %@ ist bereit.%@", PTVersionText(r.version, r.build),
                          r.notes.length ? [@" " stringByAppendingString:r.notes] : @""];
        [cell showSymbol:@"arrow.down.app.fill" tint:PTTheme.accent title:@"Neue Version des Portals" text:text
                 primary:@"Aktualisieren" secondary:@"Später"];
        cell.onPrimary = ^{ if (r) [UIApplication.sharedApplication openURL:r.installURL options:@{} completionHandler:nil]; };
        cell.onSecondary = ^{ [Notice() dismiss:DPNoticeUpdate release:r now:[NSDate date]]; [me reloadCards]; };
    } else if ([card isEqualToString:kExpiry]) {
        NSDate *e = OwnExpiry();
        [cell showSymbol:@"clock.badge.exclamationmark.fill" tint:PTTheme.alarm
                   title:[NSString stringWithFormat:@"Das Portal läuft am %@ ab", PTDateText(e)]
                    text:[NSString stringWithFormat:@"%@. Auf dem Mac muss eine neue Version veröffentlicht werden.", PTDaysLeftText(e)]
                 primary:nil secondary:@"Ausblenden"];
        cell.onSecondary = ^{ [Notice() dismiss:DPNoticeExpiry release:nil now:[NSDate date]]; [me reloadCards]; };
    } else if ([card isEqualToString:kQueue]) {
        PTInstaller *i = PTInstaller.shared;
        NSString *text = i.queueNext
            ? [NSString stringWithFormat:@"Bestätige „%@“ und kehre dann hierher zurück – als Nächstes: %@.", i.queueCurrent, i.queueNext]
            : [NSString stringWithFormat:@"Bestätige „%@“ – das ist die letzte.", i.queueCurrent];
        [cell showSymbol:@"square.and.arrow.down.on.square.fill" tint:PTTheme.accent
                   title:[NSString stringWithFormat:@"Aktualisiere %lu von %lu", (unsigned long)i.queueStarted, (unsigned long)i.queueTotal]
                    text:text primary:nil secondary:@"Abbrechen"];
        cell.onSecondary = ^{ [PTInstaller.shared cancelAll]; };
    } else if ([card isEqualToString:kNotify]) {
        [cell showSymbol:@"bell.badge.fill" tint:PTTheme.accent title:@"Bei neuen Versionen benachrichtigen?"
                    text:@"Das Portal schaut im Hintergrund nach und meldet neue Builds deiner Apps."
                 primary:@"Aktivieren" secondary:@"Nicht jetzt"];
        cell.onPrimary = ^{ [PTNotifications.shared requestAuthorization]; };
        cell.onSecondary = ^{ [PTNotifications.shared declineOffer]; };
    }
}

- (void)reloadCards {
    [NSNotificationCenter.defaultCenter postNotificationName:PTStateChanged object:PTState.shared];
}

- (UIView *)updatesHeader:(NSUInteger)count {
    UILabel *title = [PTTheme label:UIFontTextStyleFootnote weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
    title.text = @"UPDATES FÜR DIESES GERÄT";
    title.accessibilityTraits = UIAccessibilityTraitHeader;
    UIButton *all = [UIButton buttonWithType:UIButtonTypeSystem];
    UIButtonConfiguration *c = [UIButtonConfiguration plainButtonConfiguration];
    c.contentInsets = NSDirectionalEdgeInsetsZero;
    UIFont *font = [PTTheme font:UIFontTextStyleSubheadline weight:UIFontWeightSemibold];
    NSString *label = count > 1 ? @"Alle aktualisieren" : @"Aktualisieren";
    c.attributedTitle = [[NSAttributedString alloc] initWithString:label attributes:@{NSFontAttributeName: font}];
    c.baseForegroundColor = PTTheme.accent;
    all.configuration = c;
    all.enabled = !PTInstaller.shared.queueRunning;
    [all setContentHuggingPriority:UILayoutPriorityRequired forAxis:UILayoutConstraintAxisHorizontal];
    [all addTarget:self action:@selector(updateAll) forControlEvents:UIControlEventTouchUpInside];
    UIStackView *row = [[UIStackView alloc] initWithArrangedSubviews:@[title, all]];
    row.alignment = UIStackViewAlignmentLastBaseline;
    row.translatesAutoresizingMaskIntoConstraints = NO;
    UIView *v = [UIView new];
    v.preservesSuperviewLayoutMargins = YES;
    [v addSubview:row];
    [NSLayoutConstraint activateConstraints:@[
        [row.leadingAnchor constraintEqualToAnchor:v.layoutMarginsGuide.leadingAnchor],
        [row.trailingAnchor constraintEqualToAnchor:v.layoutMarginsGuide.trailingAnchor],
        [row.topAnchor constraintEqualToAnchor:v.topAnchor constant:14],
        [row.bottomAnchor constraintEqualToAnchor:v.bottomAnchor constant:-6],
    ]];
    return v;
}

- (void)updateAll {
    [PTInstaller.shared installAll:PTState.shared.catalog.updatesForThisDevice];
}

@end
